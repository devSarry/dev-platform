package identity

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// SignIn converts the provider's groups to logical names, upserts the user,
// logs them in, and records the audit event.
func SignIn(r *web.Request, principal Principal) (*models.User, error) {
	if err := Allowed(config.From(r).App.Env, principal); err != nil {
		return nil, err
	}

	groups, err := logicalGroups(r, principal)
	if err != nil {
		return nil, err
	}

	user, err := upsert(r, principal, groups)
	if err != nil {
		return nil, err
	}

	if err := auth.Login(r, &user, false); err != nil {
		return nil, err
	}

	if err := models.RecordAudit(r, &user, nil, "auth.signed_in", "user", &user.ID, map[string]any{
		"provider": principal.Provider,
	}); err != nil {
		return nil, err
	}

	return &user, nil
}

// Allowed rejects development identities outside local and testing, where the
// static provider may run.
func Allowed(env config.Environment, principal Principal) error {
	if env != config.Local && env != config.Testing && strings.HasPrefix(principal.ID, "dev-") {
		return fmt.Errorf("identity: refusing development identity %q outside local and testing", principal.ID)
	}

	return nil
}

func logicalGroups(ctx context.Context, principal Principal) ([]string, error) {
	groups := make([]string, 0, len(principal.Groups))
	for _, external := range principal.Groups {
		mapping, err := model.Query[models.GroupMapping]().
			WhereEq("provider", principal.Provider).
			WhereEq("external_id", external).
			First(ctx)
		if err != nil {
			if !db.IsNotFound(err) {
				return nil, err
			}
			if principal.Provider == ProviderStatic && !contains(groups, external) {
				groups = append(groups, external)
			}

			continue
		}

		if !contains(groups, mapping.GroupName) {
			groups = append(groups, mapping.GroupName)
		}
	}

	return groups, nil
}

func upsert(ctx context.Context, principal Principal, groups []string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("external_id", principal.ID).First(ctx)
	switch {
	case err == nil:
		err = model.Update(ctx, &user, db.Values{
			"name":     principal.Name,
			"email":    principal.Email,
			"provider": principal.Provider,
			"groups":   db.NewJSON(groups),
		})
		if err != nil {
			return models.User{}, err
		}

		return user, nil
	case !db.IsNotFound(err):
		return models.User{}, err
	}

	externalID := principal.ID
	user = models.User{
		Name:       principal.Name,
		Email:      principal.Email,
		ExternalID: &externalID,
		Provider:   principal.Provider,
		Groups:     db.NewJSON(groups),
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}

	return user, nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}

	return false
}

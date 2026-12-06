package tenants

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type NewTenant struct {
	Slug        string  `json:"slug" transform:"lowercase"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *NewTenant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug,
			rule.Required,
			rule.Max(20),
			rule.Regex(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`),
			model.Unique[models.Tenant]("slug"),
		),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateTenant()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tenants/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateTenant()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewTenant]()
	if err != nil {
		return web.Fail(err)
	}

	tenant := models.Tenant{Slug: form.Slug, Name: form.Name, Description: form.Description}
	if err := model.Create(r, &tenant); err != nil {
		return web.Fail(err)
	}

	if err := createGroupMappings(r, tenant); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "tenant.created", "tenant", &tenant.ID, map[string]any{
		"slug": tenant.Slug,
		"name": tenant.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.TenantCreated{TenantID: tenant.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.show", "tenant", tenant.Slug).
		With("status", "Tenant "+tenant.Name+" created.")
}

type tenantView struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type environmentChip struct {
	Name string `json:"name"`
	Tier string `json:"tier"`
}

type applicationSummary struct {
	Slug            string            `json:"slug"`
	Name            string            `json:"name"`
	Runtime         models.Runtime    `json:"runtime"`
	Environments    int               `json:"environments"`
	EnvironmentList []environmentChip `json:"environment_list"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	applications, err := model.Query[models.Application]().
		With("environments").
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]applicationSummary, 0, len(applications))
	for _, application := range applications {
		chips := make([]environmentChip, 0, len(application.Environments))
		for _, environment := range application.Environments {
			chips = append(chips, environmentChip{Name: environment.Name, Tier: string(environment.Tier)})
		}

		summaries = append(summaries, applicationSummary{
			Slug:            application.Slug,
			Name:            application.Name,
			Runtime:         application.Runtime,
			Environments:    len(application.Environments),
			EnvironmentList: chips,
		})
	}

	return inertia.Render("tenants/Show", inertia.Props{
		"tenant": tenantView{
			Slug:        tenant.Slug,
			Name:        tenant.Name,
			Description: tenant.Description,
		},
		"roles":        user.RolesIn(tenant),
		"applications": summaries,
		"can": map[string]bool{
			"manageApplications": user.CanManageApplications(tenant),
		},
	})
}

func createGroupMappings(r *web.Request, tenant models.Tenant) error {
	for _, role := range models.AllRoles() {
		group := tenant.Group(role)
		mapping := models.GroupMapping{
			Provider:   models.GroupProviderStatic,
			ExternalID: group,
			GroupName:  group,
		}
		if err := model.Create(r, &mapping); err != nil {
			if db.IsUniqueViolation(err) {
				continue
			}

			return err
		}
	}

	return nil
}

type memberView struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Provider   string  `json:"provider"`
	ExternalID *string `json:"external_id"`
}

type roleMembers struct {
	Role  models.Role  `json:"role"`
	Group string       `json:"group"`
	Users []memberView `json:"users"`
}

func Members(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	roles := make([]roleMembers, 0, len(models.AllRoles()))
	for _, role := range models.AllRoles() {
		group := tenant.Group(role)
		members := make([]memberView, 0)
		for _, user := range users {
			if !user.HasGroup(group) {
				continue
			}

			members = append(members, memberView{
				ID:         user.ID,
				Name:       user.Name,
				Email:      user.Email,
				Provider:   user.Provider,
				ExternalID: user.ExternalID,
			})
		}

		roles = append(roles, roleMembers{Role: role, Group: group, Users: members})
	}

	return inertia.Render("tenants/Members", inertia.Props{
		"tenant": tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"roles":  roles,
	})
}

type auditView struct {
	ID          int64          `json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	ActorEmail  string         `json:"actor_email"`
	Action      string         `json:"action"`
	SubjectType string         `json:"subject_type"`
	SubjectID   *int64         `json:"subject_id"`
	Metadata    map[string]any `json:"metadata"`
}

func Audit(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.AuditEvent]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("created_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	entries := make([]auditView, 0, len(events))
	for _, event := range events {
		entries = append(entries, auditView{
			ID:          event.ID,
			CreatedAt:   event.CreatedAt,
			ActorEmail:  event.ActorEmail,
			Action:      event.Action,
			SubjectType: event.SubjectType,
			SubjectID:   event.SubjectID,
			Metadata:    event.Metadata.V,
		})
	}

	return inertia.Render("tenants/Audit", inertia.Props{
		"tenant": tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"events": entries,
	})
}

package deployments

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"time"

	"app/events"
	"app/images"
	"app/models"
	"app/services"
	"app/support/platform"
)

type StoreDeployment struct {
	Image         string `json:"image"`
	CommitSHA     string `json:"commit_sha"`
	CommitMessage string `json:"commit_message"`
	Branch        string `json:"branch"`
}

func (f *StoreDeployment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Max(255)),
		rule.Field(&f.CommitSHA, rule.Max(40)),
		rule.Field(&f.CommitMessage, rule.Max(500)),
		rule.Field(&f.Branch, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	deployments, err := model.Query[models.Deployment]().
		WhereEq("environment_id", environment.ID).
		With("triggered_by").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("environments/Deployments", inertia.Props{
		"tenant":      tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"application": applicationView{Slug: application.Slug, Name: application.Name},
		"environment": newEnvironmentView(tenant, application, environment),
		"deployments": Views(application, deployments.Items()),
		"pagination": map[string]any{
			"page":      deployments.CurrentPage(),
			"last_page": deployments.LastPage(),
			"total":     deployments.Total(),
			"prev":      deployments.PreviousPageURL(),
			"next":      deployments.NextPageURL(),
		},
		"can": map[string]bool{
			"deploy": models.CurrentUser(r).CanDeployTo(tenant, environment),
		},
		"image_placeholder": Placeholder(application, services.From(r).Platform),
	})
}

func Store(r *web.Request) *web.Response {
	tenant, application, environment, err := environmentScope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeployToEnvironment(tenant, environment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreDeployment]()
	if err != nil {
		return web.Fail(err)
	}

	if environment.Tier == models.TierProd {
		return web.Invalid("image", "Prod is deployed by promoting a staging digest (Phase 5)")
	}

	image, err := services.From(r).Registry.Resolve(r, form.Image)
	if err != nil {
		if errors.Is(err, images.ErrInvalidReference) {
			return web.Invalid("image", err.Error())
		}

		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	deployment := models.Deployment{
		EnvironmentID:     environment.ID,
		ImageRepository:   image.Repository,
		ImageDigest:       image.Digest,
		SourceRef:         nullable(form.Image),
		CommitSHA:         nullable(form.CommitSHA),
		CommitMessage:     nullable(form.CommitMessage),
		Branch:            nullable(form.Branch),
		Trigger:           models.TriggerManual,
		ConfigGeneration:  application.SettingsVersion,
		Status:            models.DeploymentPending,
		TriggeredByUserID: &user.ID,
	}
	if err := model.Create(r, &deployment); err != nil {
		return web.Fail(err)
	}

	if err := supersedeOlder(r, environment.ID, deployment.ID); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, user, &tenant.ID, "deployment.created", "deployment", &deployment.ID, map[string]any{
		"application_id":   application.ID,
		"environment_id":   environment.ID,
		"image_repository": deployment.ImageRepository,
		"image_digest":     deployment.ImageDigest,
		"source_ref":       form.Image,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.DeploymentCreated{DeploymentID: deployment.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("environments.show", "tenant", tenant.Slug, "app", application.Slug, "env", environment.Name).
		With("status", "Deployment started.")
}

func supersedeOlder(r *web.Request, environmentID, deploymentID int64) error {
	_, err := db.Table("deployments").
		WhereEq("environment_id", environmentID).
		WhereLt("id", deploymentID).
		WhereIn("status", []string{string(models.DeploymentPending), string(models.DeploymentCommitting)}).
		Update(r, db.Values{
			"status":         string(models.DeploymentSuperseded),
			"status_message": "Superseded by a newer deployment",
		})

	return err
}

func nullable(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}

// Placeholder is the image reference hint shown in the deploy dialog.
func Placeholder(application models.Application, settings platform.Settings) string {
	return settings.RegistryHost + "/" + settings.RegistryExampleOrg + "/" + application.Slug + ":<tag>"
}

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type applicationView struct {
	Slug          string  `json:"slug"`
	Name          string  `json:"name"`
	Runtime       string  `json:"runtime"`
	RepositoryURL *string `json:"repository_url"`
}

type environmentView struct {
	Name            string     `json:"name"`
	Tier            string     `json:"tier"`
	Cluster         string     `json:"cluster"`
	DeployTrigger   string     `json:"deploy_trigger"`
	ScaleToZero     *bool      `json:"scale_to_zero"`
	Status          string     `json:"status"`
	StatusMessage   *string    `json:"status_message"`
	URL             *string    `json:"url"`
	LatestRevision  *string    `json:"latest_revision"`
	StatusCheckedAt *time.Time `json:"status_checked_at"`
	Namespace       string     `json:"namespace"`
}

func newEnvironmentView(tenant models.Tenant, application models.Application, environment models.Environment) environmentView {
	return environmentView{
		Name:            environment.Name,
		Tier:            string(environment.Tier),
		Cluster:         environment.Cluster,
		DeployTrigger:   string(environment.DeployTrigger),
		ScaleToZero:     environment.ScaleToZero,
		Status:          string(environment.Status),
		StatusMessage:   environment.StatusMessage,
		URL:             environment.URL,
		LatestRevision:  environment.LatestRevision,
		StatusCheckedAt: environment.StatusCheckedAt,
		Namespace:       tenant.Slug + "-" + application.Slug + "-" + environment.Name,
	}
}

func environmentScope(r *web.Request) (models.Tenant, models.Application, models.Environment, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.Application{}, models.Environment{}, err
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return tenant, application, models.Environment{}, err
	}

	environment, err := model.Related[models.Environment](&application, "environments").FromRoute(r, "env")

	return tenant, application, environment, err
}

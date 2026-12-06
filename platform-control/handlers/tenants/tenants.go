package tenants

import (
	"sort"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	deploymentdata "app/handlers/deployments"
	"app/models"
	"app/observability"
	"app/services"
)

const (
	overviewWindow = 10 * time.Hour
	overviewPoints = 24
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

func newTenantView(tenant models.Tenant) tenantView {
	return tenantView{Slug: tenant.Slug, Name: tenant.Name, Description: tenant.Description}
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

func Applications(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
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

	user := models.CurrentUser(r)

	return inertia.Render("tenants/Applications", inertia.Props{
		"tenant":       newTenantView(tenant),
		"roles":        user.RolesIn(tenant),
		"applications": summaries,
		"can": map[string]bool{
			"manageApplications": user.CanManageApplications(tenant),
		},
	})
}

type overviewEnvironment struct {
	ApplicationSlug    string                         `json:"application_slug"`
	ApplicationName    string                         `json:"application_name"`
	ApplicationRuntime string                         `json:"application_runtime"`
	Name               string                         `json:"name"`
	Tier               string                         `json:"tier"`
	Status             string                         `json:"status"`
	URL                *string                        `json:"url"`
	Namespace          string                         `json:"namespace"`
	Requests           *observability.Summary         `json:"requests"`
	Deployment         *deploymentdata.DeploymentView `json:"deployment"`
}

type alertView struct {
	Severity    string    `json:"severity"`
	Title       string    `json:"title"`
	Environment string    `json:"environment"`
	Since       time.Time `json:"since"`
}

func Overview(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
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

	type target struct {
		application models.Application
		environment models.Environment
	}
	targets := make([]target, 0)
	environmentIDs := make([]int64, 0)
	namespaces := make([]string, 0)
	for _, application := range applications {
		for _, environment := range application.Environments {
			targets = append(targets, target{application: application, environment: environment})
			environmentIDs = append(environmentIDs, environment.ID)
			namespaces = append(namespaces, namespaceFor(tenant, application, environment))
		}
	}

	latest := make(map[int64]models.Deployment, len(targets))
	if len(environmentIDs) > 0 {
		deployments, err := model.Query[models.Deployment]().
			WhereIn("environment_id", environmentIDs).
			With("triggered_by").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		for _, deployment := range deployments {
			if _, seen := latest[deployment.EnvironmentID]; !seen {
				latest[deployment.EnvironmentID] = deployment
			}
		}
	}

	now := date.Now(r)
	sort.Strings(namespaces)
	summaries, metricsErr := services.From(r).Metrics.Summaries(
		r,
		namespaces,
		now.Add(-overviewWindow),
		now,
		overviewWindow/overviewPoints,
	)

	user := models.CurrentUser(r)
	props := inertia.Props{
		"tenant": newTenantView(tenant),
		"roles":  user.RolesIn(tenant),
		"alerts": []alertView{},
		"can": map[string]bool{
			"manageApplications": user.CanManageApplications(tenant),
		},
		"metrics_error": "",
		"alerts_error":  "",
	}
	if metricsErr != nil {
		props["metrics_error"] = metricsErr.Error()
	}

	if active, err := services.From(r).Alerts.Active(r, tenant.Slug); err != nil {
		props["alerts_error"] = err.Error()
	} else {
		views := make([]alertView, 0, len(active))
		for _, alert := range active {
			environment := strings.TrimSpace(alert.App + " · " + alert.Environment)
			if environment == "" {
				environment = alert.Environment
			}
			views = append(views, alertView{
				Severity:    alert.Severity,
				Title:       alert.Title,
				Environment: environment,
				Since:       alert.Since,
			})
		}
		props["alerts"] = views
	}

	rows := make([]overviewEnvironment, 0, len(targets))
	for _, item := range targets {
		namespace := namespaceFor(tenant, item.application, item.environment)
		row := overviewEnvironment{
			ApplicationSlug:    item.application.Slug,
			ApplicationName:    item.application.Name,
			ApplicationRuntime: string(item.application.Runtime),
			Name:               item.environment.Name,
			Tier:               string(item.environment.Tier),
			Status:             string(item.environment.Status),
			URL:                item.environment.URL,
			Namespace:          namespace,
		}

		if metricsErr == nil {
			summary, found := summaries[namespace]
			if !found {
				summary = observability.Summary{Points: []observability.Point{}}
			}
			row.Requests = &summary
		}
		if deployment, found := latest[item.environment.ID]; found {
			view := deploymentdata.View(item.application, deployment)
			row.Deployment = &view
		}

		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ApplicationName == rows[j].ApplicationName {
			return rows[i].Name < rows[j].Name
		}

		return rows[i].ApplicationName < rows[j].ApplicationName
	})
	props["environments"] = rows

	return inertia.Render("tenants/Overview", props)
}

type networkEnvironment struct {
	ApplicationSlug string  `json:"application_slug"`
	ApplicationName string  `json:"application_name"`
	Name            string  `json:"name"`
	Tier            string  `json:"tier"`
	Status          string  `json:"status"`
	URL             *string `json:"url"`
	Namespace       string  `json:"namespace"`
}

func Network(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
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

	environments := make([]networkEnvironment, 0)
	for _, application := range applications {
		for _, environment := range application.Environments {
			environments = append(environments, networkEnvironment{
				ApplicationSlug: application.Slug,
				ApplicationName: application.Name,
				Name:            environment.Name,
				Tier:            string(environment.Tier),
				Status:          string(environment.Status),
				URL:             environment.URL,
				Namespace:       namespaceFor(tenant, application, environment),
			})
		}
	}

	return inertia.Render("tenants/Network", inertia.Props{
		"tenant":       newTenantView(tenant),
		"environments": environments,
	})
}

type tenantResourceView struct {
	ID              int64             `json:"id"`
	Kind            string            `json:"kind"`
	Status          string            `json:"status"`
	Error           *string           `json:"error"`
	Summary         map[string]string `json:"summary"`
	ApplicationSlug string            `json:"application_slug"`
	ApplicationName string            `json:"application_name"`
	Environment     string            `json:"environment"`
	Path            string            `json:"path"`
}

func Resources(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	applications, err := model.Query[models.Application]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]tenantResourceView, 0)
	for _, application := range applications {
		environments, err := model.Query[models.Environment]().
			WhereEq("application_id", application.ID).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(environments) == 0 {
			continue
		}

		ids := make([]int64, 0, len(environments))
		names := make(map[int64]string, len(environments))
		for _, environment := range environments {
			ids = append(ids, environment.ID)
			names[environment.ID] = environment.Name
		}

		resources, err := model.Query[models.EnvironmentResource]().
			WhereIn("environment_id", ids).
			OrderBy("kind").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		for _, resource := range resources {
			environment := names[resource.EnvironmentID]
			rows = append(rows, tenantResourceView{
				ID:              resource.ID,
				Kind:            string(resource.Kind),
				Status:          string(resource.Status),
				Error:           resource.Error,
				Summary:         resource.Summary.V,
				ApplicationSlug: application.Slug,
				ApplicationName: application.Name,
				Environment:     environment,
				Path:            "/tenants/" + tenant.Slug + "/apps/" + application.Slug + "/envs/" + environment,
			})
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ApplicationName != rows[j].ApplicationName {
			return rows[i].ApplicationName < rows[j].ApplicationName
		}
		if rows[i].Environment != rows[j].Environment {
			return rows[i].Environment < rows[j].Environment
		}

		return models.ResourceKind(rows[i].Kind).Order() < models.ResourceKind(rows[j].Kind).Order()
	})

	return inertia.Render("tenants/Resources", inertia.Props{
		"tenant":    newTenantView(tenant),
		"resources": rows,
	})
}

func Usage(r *web.Request) *web.Response {
	return renderTenantPage(r, "tenants/Usage")
}

func renderTenantPage(r *web.Request, page string) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render(page, inertia.Props{"tenant": newTenantView(tenant)})
}

type UpdateTenant struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *UpdateTenant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Settings(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("tenants/Settings", inertia.Props{
		"tenant": newTenantView(tenant),
		"can": map[string]bool{
			"manageTenant": models.CurrentUser(r).CanManageTenant(tenant),
		},
	})
}

func Update(r *web.Request) *web.Response {
	tenant, err := tenantFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTenant]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &tenant, db.Values{
		"name":        form.Name,
		"description": form.Description,
	}); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "tenant.updated", "tenant", &tenant.ID, map[string]any{
		"slug": tenant.Slug,
		"name": tenant.Name,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings", "tenant", tenant.Slug).
		With("status", "Tenant settings saved.")
}

func tenantFromRoute(r *web.Request) (models.Tenant, error) {
	return model.FromRoute[models.Tenant](r, "tenant")
}

func namespaceFor(tenant models.Tenant, application models.Application, environment models.Environment) string {
	return tenant.Slug + "-" + application.Slug + "-" + environment.Name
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
	tenant, err := tenantFromRoute(r)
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
	tenant, err := tenantFromRoute(r)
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

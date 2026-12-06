package manifests

import (
	"path"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/renderer"
	"app/services"
)

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func Show(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	input, err := actions.RenderInput(r, tenant, services.From(r).Alerts)
	if err != nil {
		return web.Fail(err)
	}

	rendered, err := renderer.RenderTenant(input, actions.RenderOptions(services.From(r).Platform))
	if err != nil {
		return web.Fail(err)
	}

	files := appFiles(tenant, application, rendered)
	selected := r.URL.Query().Get("file")
	if !contains(files, selected) && len(files) > 0 {
		selected = files[0].Path
	}

	return inertia.Render("manifests/Show", inertia.Props{
		"tenant":      map[string]string{"slug": tenant.Slug, "name": tenant.Name},
		"application": map[string]string{"slug": application.Slug, "name": application.Name},
		"files":       files,
		"selected":    selected,
	})
}

func appFiles(tenant models.Tenant, application models.Application, rendered renderer.Files) []File {
	appPrefix := "apps/" + application.Slug + "/"
	fluxPrefix := tenant.Slug + "-" + application.Slug + "-"

	files := make([]File, 0, len(rendered))
	for _, filePath := range rendered.Paths() {
		switch {
		case strings.HasPrefix(filePath, appPrefix):
		case strings.HasPrefix(filePath, "clusters/local/") && strings.HasPrefix(path.Base(filePath), fluxPrefix):
		default:
			continue
		}

		files = append(files, File{Path: filePath, Content: string(rendered[filePath])})
	}

	return files
}

func contains(files []File, selected string) bool {
	for _, file := range files {
		if file.Path == selected {
			return true
		}
	}

	return false
}

func ShowEnvironment(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	application, err := model.Related[models.Application](&tenant, "applications").FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	environment, err := model.Related[models.Environment](&application, "environments").FromRoute(r, "env")
	if err != nil {
		return web.Fail(err)
	}

	input, err := actions.RenderInput(r, tenant, services.From(r).Alerts)
	if err != nil {
		return web.Fail(err)
	}

	rendered, err := renderer.RenderTenant(input, actions.RenderOptions(services.From(r).Platform))
	if err != nil {
		return web.Fail(err)
	}

	files := environmentFiles(tenant, application, environment, rendered)
	selected := r.URL.Query().Get("file")
	if !contains(files, selected) && len(files) > 0 {
		selected = files[0].Path
	}

	return inertia.Render("manifests/Show", inertia.Props{
		"tenant":      map[string]string{"slug": tenant.Slug, "name": tenant.Name},
		"application": map[string]string{"slug": application.Slug, "name": application.Name},
		"environment": map[string]string{"name": environment.Name, "tier": string(environment.Tier)},
		"files":       files,
		"selected":    selected,
	})
}

func environmentFiles(tenant models.Tenant, application models.Application, environment models.Environment, rendered renderer.Files) []File {
	envPrefix := "apps/" + application.Slug + "/envs/" + environment.Name + "/"
	fluxPath := "clusters/" + environment.Cluster + "/" + tenant.Slug + "-" + application.Slug + "-" + environment.Name + ".yaml"

	files := make([]File, 0, len(rendered))
	for _, filePath := range rendered.Paths() {
		if !strings.HasPrefix(filePath, envPrefix) && filePath != fluxPath {
			continue
		}

		files = append(files, File{Path: filePath, Content: string(rendered[filePath])})
	}

	return files
}

package deployments

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cluster"
	"app/models"
	"app/notify"
	"app/services"
)

var terminalReasons = map[string]bool{
	"ReconciliationFailed": true,
	"HealthCheckFailed":    true,
	"BuildFailed":          true,
	"RevisionFailed":       true,
	"ContainerMissing":     true,
}

// SyncDeployment commits a deployment's image to the tenant's deploy
// repository.
func SyncDeployment(ctx context.Context, deploymentID int64) error {
	deployment, err := model.Find[models.Deployment](ctx, deploymentID)
	if err != nil {
		return err
	}
	if deployment.Status == models.DeploymentSuperseded {
		return nil
	}

	environment, application, err := deploymentScope(ctx, deployment)
	if err != nil {
		return err
	}

	git := services.From(ctx).GitOps
	if !git.Enabled() {
		return updateDeployment(ctx, &deployment, db.Values{
			"status":         string(models.DeploymentSyncing),
			"status_message": "GitOps disabled",
		})
	}

	if err := updateDeployment(ctx, &deployment, db.Values{
		"status":         string(models.DeploymentCommitting),
		"status_message": "Committing to the deploy repository",
	}); err != nil {
		return err
	}

	if err := git.EnsureTenantRepo(ctx, application.Tenant.Slug); err != nil {
		return failDeployment(ctx, deployment, err)
	}
	if _, err := git.SyncPlatformTenants(ctx, "deploy"); err != nil {
		return failDeployment(ctx, deployment, err)
	}

	message := fmt.Sprintf("deploy %s/%s %s", application.Slug, environment.Name, shortDigest(deployment.ImageDigest))
	result, err := git.SyncTenantCommit(ctx, application.TenantID, "deploy", message)
	if err != nil {
		return failDeployment(ctx, deployment, err)
	}

	values := db.Values{
		"status":         string(models.DeploymentSyncing),
		"status_message": fmt.Sprintf("Waiting for Flux to apply commit %s", shortCommit(result.Commit)),
	}
	if result.Commit != "" {
		values["git_commit"] = result.Commit
	}

	return updateDeployment(ctx, &deployment, values)
}

func failDeployment(ctx context.Context, deployment models.Deployment, cause error) error {
	message := cause.Error()
	if err := updateDeployment(ctx, &deployment, db.Values{
		"status":         string(models.DeploymentFailed),
		"status_message": message,
		"finished_at":    date.Now(ctx),
	}); err != nil {
		return err
	}

	if environment, application, err := deploymentScope(ctx, deployment); err == nil {
		notifyDeployment(ctx, environment, application, deployment, false, message)
	}

	return nil
}

func updateDeployment(ctx context.Context, deployment *models.Deployment, values db.Values) error {
	values["updated_at"] = date.Now(ctx)

	return model.Update(ctx, deployment, values)
}

// CollectEnvironmentStatus reads Flux and Knative status and records the
// environment's plain-language state and deployment transitions.
func CollectEnvironmentStatus(ctx context.Context, environmentID int64) error {
	environment, application, err := environmentScope(ctx, environmentID)
	if err != nil {
		return err
	}

	namespace := environment.Namespace()
	reader := services.From(ctx).Status

	kustomizations, err := reader.Kustomizations(ctx, []string{
		namespace + "-infra",
		namespace + "-predeploy",
		namespace,
	})
	if err != nil {
		return err
	}

	knativeServices, err := reader.Services(ctx, namespace)
	if err != nil {
		return err
	}

	active, err := environment.ActiveDeployment(ctx)
	if err != nil {
		return err
	}

	infra := kustomizations[namespace+"-infra"]
	appKustomization := kustomizations[namespace]
	web := webService(knativeServices, application)
	appDeployed := active != nil

	status, message, url := environmentReadiness(environment, application, infra, appKustomization, web, appDeployed, active)
	now := date.Now(ctx)

	if err := model.Update(ctx, &environment, db.Values{
		"status":            string(status),
		"status_message":    message,
		"url":               nullableString(url),
		"latest_revision":   nullableString(webRevision(web)),
		"status_checked_at": now,
	}); err != nil {
		return err
	}

	deployments, err := model.Query[models.Deployment]().
		WhereEq("environment_id", environment.ID).
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return err
	}

	newestLive := int64(0)
	for _, deployment := range deployments {
		if deployment.Status == models.DeploymentLive && deployment.ID > newestLive {
			newestLive = deployment.ID
		}
	}

	for i := range deployments {
		deployment := &deployments[i]
		if newestLive != 0 && deployment.ID != newestLive && deployment.ID < newestLive &&
			(deployment.Status == models.DeploymentLive || deployment.Status == models.DeploymentSyncing ||
				deployment.Status == models.DeploymentPending || deployment.Status == models.DeploymentCommitting) {
			if err := supersedeDeployment(ctx, deployment); err != nil {
				return err
			}
			continue
		}
		if deployment.Status != models.DeploymentSyncing {
			continue
		}

		if live, reason := deploymentOutcome(deployment, appKustomization, web, now); live || reason != "" {
			values := db.Values{"status_message": reason}
			if live {
				values["status"] = string(models.DeploymentLive)
				values["finished_at"] = now
				if web != nil && web.LatestReadyRevision != "" {
					values["status_message"] = "Live: revision " + web.LatestReadyRevision + " serving"
				} else {
					values["status_message"] = "Live"
				}
			} else {
				values["status"] = string(models.DeploymentFailed)
				values["finished_at"] = now
			}
			if err := updateDeployment(ctx, deployment, values); err != nil {
				return err
			}

			notifyDeployment(ctx, environment, application, *deployment, live, reason)
		}
	}

	return nil
}

func notifyDeployment(ctx context.Context, environment models.Environment, application models.Application, deployment models.Deployment, live bool, reason string) {
	if application.Tenant == nil {
		return
	}

	label := application.Slug + " · " + environment.Name
	digest := deployment.ImageDigest
	if len(digest) > 19 {
		digest = digest[:19] + "…"
	}

	title := label + ": deployment failed"
	body := label + ": deployment " + digest + " failed"
	if reason != "" {
		body += " — " + reason
	}
	if live {
		title = label + ": deployment live"
		body = label + ": deployment " + digest + " is live"
	}

	url := strings.TrimRight(config.From(ctx).App.URL, "/") +
		"/tenants/" + application.Tenant.Slug + "/apps/" + application.Slug + "/envs/" + environment.Name

	_ = notify.Dispatch(ctx, services.From(ctx).Notify, application.TenantID, notify.Event{
		Category:         notify.CategoryDeployment,
		DeploymentFailed: !live,
		Message: notify.Message{
			Title:    title,
			Body:     body,
			URL:      url,
			Severity: severityFor(live),
		},
	})
}

func severityFor(live bool) string {
	if live {
		return "success"
	}

	return "critical"
}

func deploymentScope(ctx context.Context, deployment models.Deployment) (models.Environment, models.Application, error) {
	environment, err := model.Find[models.Environment](ctx, deployment.EnvironmentID)
	if err != nil {
		return environment, models.Application{}, err
	}

	application, err := model.Related[models.Application](&environment, "application").First(ctx)
	if err != nil {
		return environment, application, err
	}

	tenant, err := model.Related[models.Tenant](&application, "tenant").First(ctx)
	if err != nil {
		return environment, application, err
	}

	application.Tenant = &tenant
	environment.Application = &application

	return environment, application, nil
}

func environmentScope(ctx context.Context, environmentID int64) (models.Environment, models.Application, error) {
	deployment := models.Deployment{EnvironmentID: environmentID}

	return deploymentScope(ctx, deployment)
}

func webService(services []cluster.ServiceStatus, application models.Application) *cluster.ServiceStatus {
	name := application.Settings.V.Name
	if name == "" {
		name = application.Slug
	}

	for i := range services {
		if services[i].Name == name {
			return &services[i]
		}
	}

	return nil
}

func hasWebProcess(application models.Application) bool {
	for _, process := range application.Settings.V.Processes {
		if process.Type == "web" {
			return true
		}
	}

	return false
}

func environmentReadiness(
	environment models.Environment,
	application models.Application,
	infra cluster.KustomizationStatus,
	appKustomization cluster.KustomizationStatus,
	web *cluster.ServiceStatus,
	appDeployed bool,
	active *models.Deployment,
) (models.EnvironmentStatus, string, string) {
	if reason := terminalMessage(infra, web); reason != "" {
		return models.StatusFailed, reason, serviceURL(web)
	}
	if appDeployed {
		if appKustomization.Ready == false && terminalReasons[appKustomization.Reason] {
			return models.StatusFailed, plainFailure(appKustomization.Message, appKustomization.Reason), serviceURL(web)
		}
	}

	if !appDeployed && environment.Status == models.StatusPending {
		return models.StatusPending, "Waiting for the first deployment", serviceURL(web)
	}

	if !infra.Ready {
		return models.StatusProvisioning, waitingMessage(infra, active, environment), serviceURL(web)
	}

	if !appDeployed {
		return models.StatusReady, "Environment infrastructure is ready", serviceURL(web)
	}

	if !appKustomization.Ready {
		return models.StatusProvisioning, waitingMessage(appKustomization, active, environment), serviceURL(web)
	}

	if hasWebProcess(application) {
		if web == nil {
			return models.StatusProvisioning, "Waiting for the web service to be created", serviceURL(web)
		}
		if !web.Ready {
			return models.StatusProvisioning, plainFailure(web.Message, web.Reason), web.URL
		}
	}

	if web != nil && web.LatestReadyRevision != "" {
		return models.StatusReady, "Live: revision " + web.LatestReadyRevision + " serving", serviceURL(web)
	}

	return models.StatusReady, "Environment is ready", serviceURL(web)
}

func terminalMessage(infra cluster.KustomizationStatus, web *cluster.ServiceStatus) string {
	if infra.Ready == false && terminalReasons[infra.Reason] {
		return plainFailure(infra.Message, infra.Reason)
	}
	if web != nil && !web.Ready && terminalReasons[web.Reason] {
		return plainFailure(web.Message, web.Reason)
	}

	return ""
}

func waitingMessage(status cluster.KustomizationStatus, active *models.Deployment, environment models.Environment) string {
	if status.Message != "" && status.Reason != "" && status.Reason != "Progressing" {
		return status.Message
	}
	if active != nil && active.GitCommit != nil {
		return "Waiting for Flux to apply commit " + shortCommit(*active.GitCommit)
	}

	return "Waiting for Flux to reconcile the environment"
}

func plainFailure(message, reason string) string {
	switch reason {
	case "RevisionFailed", "ContainerMissing":
		if message != "" {
			return "Image could not be pulled: " + message
		}

		return "Image could not be pulled"
	default:
		if message != "" {
			return message
		}
		if reason != "" {
			return reason
		}

		return "Deployment failed"
	}
}

func webRevision(web *cluster.ServiceStatus) string {
	if web == nil {
		return ""
	}

	return web.LatestReadyRevision
}

func serviceURL(web *cluster.ServiceStatus) string {
	if web == nil {
		return ""
	}

	return web.URL
}

func deploymentOutcome(deployment *models.Deployment, appKustomization cluster.KustomizationStatus, web *cluster.ServiceStatus, now time.Time) (bool, string) {
	if appKustomization.Ready == false && terminalReasons[appKustomization.Reason] {
		return false, plainFailure(appKustomization.Message, appKustomization.Reason)
	}
	if web != nil && !web.Ready && terminalReasons[web.Reason] {
		return false, plainFailure(web.Message, web.Reason)
	}

	webReady := web != nil && web.Ready
	if deployment.GitCommit != nil &&
		appKustomization.Ready &&
		webReady &&
		strings.Contains(appKustomization.LastAppliedRevision, *deployment.GitCommit) {
		return true, ""
	}

	if now.Sub(deployment.StartedAt) > 10*time.Minute {
		return false, "Timed out waiting for the deployment to become live"
	}

	return false, ""
}

func supersedeDeployment(ctx context.Context, deployment *models.Deployment) error {
	return updateDeployment(ctx, deployment, db.Values{
		"status":         string(models.DeploymentSuperseded),
		"status_message": "Superseded by a newer deployment",
	})
}

func shortDigest(digest string) string {
	if len(digest) > 19 {
		return digest[7:19]
	}
	if len(digest) > 7 {
		return digest[7:]
	}

	return digest
}

func shortCommit(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}

	return commit
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

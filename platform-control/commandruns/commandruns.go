// Package commandruns turns one-off command runs into Git commits and follows
// the Kubernetes Jobs Flux creates for them.
package commandruns

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cluster"
	"app/models"
	"app/services"
)

// CommandLabel marks the Jobs and pods of one command run.
const CommandLabel = "platform.example.com/command-run"

// ExpiryFor marks runs that never reached the cluster as expired.
const ExpiryFor = 10 * time.Minute

// Sync commits a pending run to the tenant's deploy repository and asks Flux to
// reconcile its commands Kustomization.
func Sync(ctx context.Context, runID int64) error {
	run, err := model.Find[models.CommandRun](ctx, runID)
	if err != nil {
		return err
	}
	if run.Status != models.CommandRunPending {
		return nil
	}

	environment, application, tenant, err := scope(ctx, run.EnvironmentID)
	if err != nil {
		return err
	}

	git := services.From(ctx).GitOps
	if !git.Enabled() {
		slog.InfoContext(ctx, "gitops: disabled, leaving command run pending", "command_run_id", run.ID)

		return nil
	}

	if err := git.EnsureTenantRepo(ctx, tenant.Slug); err != nil {
		return err
	}
	message := fmt.Sprintf("command %s/%s #%d: %s", application.Slug, environment.Name, run.ID, run.Command)
	result, err := git.SyncTenantCommit(ctx, tenant.ID, "command", message)
	if err != nil {
		return err
	}

	values := db.Values{
		"status":     string(models.CommandRunCommitted),
		"updated_at": date.Now(ctx),
	}
	if result.Commit != "" {
		values["git_commit"] = result.Commit
	}
	if err := model.Update(ctx, &run, values); err != nil {
		return err
	}

	// Flux picks the commit up on its interval; the annotation just removes the
	// wait. A failed request must not fail the commit that already landed.
	if err := services.From(ctx).Status.RequestReconcile(ctx, environment.Namespace()+"-commands"); err != nil {
		slog.WarnContext(ctx, "cluster: could not request an immediate command reconcile", "error", err)
	}

	return nil
}

// CollectEnvironment maps the environment's command Jobs onto their runs and
// expires runs that never started.
func CollectEnvironment(ctx context.Context, environmentID int64) error {
	runs, err := model.Query[models.CommandRun]().
		WhereEq("environment_id", environmentID).
		WhereIn("status", []string{
			string(models.CommandRunPending),
			string(models.CommandRunCommitted),
			string(models.CommandRunRunning),
		}).
		OrderBy("id").
		Get(ctx)
	if err != nil || len(runs) == 0 {
		return err
	}

	environment, _, _, err := scope(ctx, environmentID)
	if err != nil {
		return err
	}

	jobs, err := services.From(ctx).Status.Jobs(ctx, environment.Namespace(), CommandLabel)
	if err != nil {
		return err
	}
	byRun := make(map[string]cluster.JobStatus, len(jobs))
	for _, job := range jobs {
		byRun[job.CommandRun] = job
	}

	now := date.Now(ctx)
	for _, run := range runs {
		job, found := byRun[strconv.FormatInt(run.ID, 10)]
		if !found {
			if run.Status != models.CommandRunRunning && run.StartedAt == nil && now.Sub(run.CreatedAt) > ExpiryFor {
				if err := updateRun(ctx, &run, db.Values{
					"status":      string(models.CommandRunExpired),
					"finished_at": now,
				}); err != nil {
					return err
				}
			}
			continue
		}

		values := jobValues(run, job, now)
		if len(values) == 0 {
			continue
		}
		if err := updateRun(ctx, &run, values); err != nil {
			return err
		}
	}

	return nil
}

func jobValues(run models.CommandRun, job cluster.JobStatus, now time.Time) db.Values {
	values := db.Values{}
	if job.StartTime != nil && run.StartedAt == nil {
		values["started_at"] = *job.StartTime
	}
	if job.ExitCode != nil {
		values["exit_code"] = *job.ExitCode
	}

	switch {
	case job.Failed:
		values["status"] = string(models.CommandRunFailed)
		values["finished_at"] = completion(job, now)
	case job.Succeeded:
		values["status"] = string(models.CommandRunSucceeded)
		values["finished_at"] = completion(job, now)
	case job.Active && (job.StartTime != nil || run.StartedAt != nil):
		values["status"] = string(models.CommandRunRunning)
	}

	return values
}

func completion(job cluster.JobStatus, now time.Time) time.Time {
	if job.CompletionTime != nil {
		return *job.CompletionTime
	}

	return now
}

func updateRun(ctx context.Context, run *models.CommandRun, values db.Values) error {
	values["updated_at"] = date.Now(ctx)

	return model.Update(ctx, run, values)
}

func scope(ctx context.Context, environmentID int64) (models.Environment, models.Application, models.Tenant, error) {
	environment, err := model.Find[models.Environment](ctx, environmentID)
	if err != nil {
		return environment, models.Application{}, models.Tenant{}, err
	}

	application, err := model.Related[models.Application](&environment, "application").First(ctx)
	if err != nil {
		return environment, application, models.Tenant{}, err
	}

	tenant, err := model.Related[models.Tenant](&application, "tenant").First(ctx)
	if err != nil {
		return environment, application, tenant, err
	}

	application.Tenant = &tenant
	environment.Application = &application

	return environment, application, tenant, nil
}

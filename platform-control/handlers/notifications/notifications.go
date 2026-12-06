package notifications

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/notify"
	"app/services"
)

type tenantView struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type categoryView struct {
	Deployments        string `json:"deployments"`
	Alerts             bool   `json:"alerts"`
	EnvironmentChanges bool   `json:"environment_changes"`
	ResourceChanges    bool   `json:"resource_changes"`
}

func viewCategories(categories models.NotificationCategories) categoryView {
	categories = categories.Normalized()

	return categoryView{
		Deployments:        categories.Deployments,
		Alerts:             categories.Alerts == "on",
		EnvironmentChanges: categories.EnvironmentChanges == "on",
		ResourceChanges:    categories.ResourceChanges == "on",
	}
}

type channelView struct {
	ID         int64        `json:"id"`
	Kind       string       `json:"kind"`
	Name       string       `json:"name"`
	Target     string       `json:"target"`
	IsDefault  bool         `json:"is_default"`
	Categories categoryView `json:"categories"`
	CreatedAt  time.Time    `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTenant(tenant)); err != nil {
		return web.Fail(err)
	}

	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := make([]channelView, 0, len(channels))
	for _, channel := range channels {
		target := strings.Join(channel.Emails.V, ", ")
		if channel.Kind == models.ChannelSlack {
			target = "Webhook ••••"
		}

		views = append(views, channelView{
			ID:         channel.ID,
			Kind:       string(channel.Kind),
			Name:       channel.Name,
			Target:     target,
			IsDefault:  channel.IsDefault,
			Categories: viewCategories(channel.Categories.V),
			CreatedAt:  channel.CreatedAt,
		})
	}

	return inertia.Render("tenants/Notifications", inertia.Props{
		"tenant":   tenantView{Slug: tenant.Slug, Name: tenant.Name},
		"channels": views,
		"can": map[string]bool{
			"manageChannels": models.CurrentUser(r).CanManageNotificationChannels(tenant),
		},
	})
}

type categoryForm struct {
	Deployments        string `json:"deployments"`
	Alerts             bool   `json:"alerts"`
	EnvironmentChanges bool   `json:"environment_changes"`
	ResourceChanges    bool   `json:"resource_changes"`
}

func (c categoryForm) model() models.NotificationCategories {
	deployments := c.Deployments
	if deployments != "all" && deployments != "failures" && deployments != "off" {
		deployments = "all"
	}

	return models.NotificationCategories{
		Deployments:        deployments,
		Alerts:             onOff(c.Alerts),
		EnvironmentChanges: onOff(c.EnvironmentChanges),
		ResourceChanges:    onOff(c.ResourceChanges),
	}
}

func onOff(value bool) string {
	if value {
		return "on"
	}

	return "off"
}

type NewChannel struct {
	Kind       string       `json:"kind"`
	Name       string       `json:"name"`
	WebhookURL string       `json:"webhook_url"`
	Emails     []string     `json:"emails"`
	IsDefault  bool         `json:"is_default"`
	Categories categoryForm `json:"categories"`
}

func (f *NewChannel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("slack", "email")),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.WebhookURL, rule.Max(2000), rule.When(f.Kind == "slack", rule.Required, rule.URL)),
		rule.Field(&f.Emails, rule.Max(20), rule.When(f.Kind == "email", rule.Required), rule.Each(rule.Required, rule.Email)),
	)
}

func Store(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageNotificationChannels(tenant)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewChannel]()
	if err != nil {
		return web.Fail(err)
	}

	channel := models.NewNotificationChannel(tenant.ID, models.ChannelKind(form.Kind), form.Name)
	channel.IsDefault = form.IsDefault
	channel.Categories = db.NewJSON(form.Categories.model())
	if models.ChannelKind(form.Kind) == models.ChannelEmail {
		channel.Emails = db.NewJSON(normalizeEmails(form.Emails))
	}
	if err := model.Create(r, &channel); err != nil {
		return web.Fail(err)
	}

	if models.ChannelKind(form.Kind) == models.ChannelSlack {
		name := secretName(channel.ID)
		if err := services.From(r).Secrets.Put(r, secretKey(tenant.Slug), map[string]string{name: form.WebhookURL}); err != nil {
			return web.Fail(err)
		}
		if err := model.Update(r, &channel, db.Values{"secret_name": name}); err != nil {
			return web.Fail(err)
		}
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "notification_channel.created", "notification_channel", &channel.ID, map[string]any{
		"kind": channel.Kind,
		"name": channel.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.RerenderTenant(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings.notifications", "tenant", tenant.Slug).
		With("status", "Notification channel "+channel.Name+" added.")
}

func Destroy(r *web.Request) *web.Response {
	tenant, channel, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageNotificationChannels(tenant)); err != nil {
		return web.Fail(err)
	}

	if channel.Kind == models.ChannelSlack && channel.SecretName != nil {
		if err := services.From(r).Secrets.Delete(r, secretKey(tenant.Slug), *channel.SecretName); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &channel); err != nil {
		return web.Fail(err)
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "notification_channel.deleted", "notification_channel", &channel.ID, map[string]any{
		"kind": channel.Kind,
		"name": channel.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.RerenderTenant(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings.notifications", "tenant", tenant.Slug).
		With("status", "Notification channel "+channel.Name+" removed.")
}

func Test(r *web.Request) *web.Response {
	tenant, channel, err := scope(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageNotificationChannels(tenant)); err != nil {
		return web.Fail(err)
	}

	target := notify.Target{Kind: string(channel.Kind), Name: channel.Name, Emails: channel.Emails.V}
	if channel.Kind == models.ChannelSlack && channel.SecretName != nil {
		target.SecretKey = secretKey(tenant.Slug)
		target.SecretName = *channel.SecretName
	}

	message := notify.Message{
		Title: tenant.Name + " test notification",
		Body:  "This is a test message from " + tenant.Name + " on the developer platform.",
		URL:   config.From(r).App.URL,
	}
	if err := services.From(r).Notify.Send(r, target, message); err != nil {
		return web.RedirectRoute("tenants.settings.notifications", "tenant", tenant.Slug).
			With("error", "Test notification failed: "+err.Error())
	}

	if err := models.RecordAudit(r, models.CurrentUser(r), &tenant.ID, "notification_channel.tested", "notification_channel", &channel.ID, map[string]any{
		"kind": channel.Kind,
		"name": channel.Name,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tenants.settings.notifications", "tenant", tenant.Slug).
		With("status", "Test notification sent to "+channel.Name+".")
}

func scope(r *web.Request) (models.Tenant, models.NotificationChannel, error) {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return tenant, models.NotificationChannel{}, err
	}

	channel, err := model.FromRoute[models.NotificationChannel](r, "channel")
	if err != nil || channel.TenantID != tenant.ID {
		return tenant, models.NotificationChannel{}, err
	}

	return tenant, channel, nil
}

func secretKey(tenant string) string {
	return tenant + "-notifications"
}

func secretName(channelID int64) string {
	return "SLACK_WEBHOOK_" + strconv.FormatInt(channelID, 10)
}

func normalizeEmails(emails []string) []string {
	seen := map[string]bool{}
	results := make([]string, 0, len(emails))
	for _, email := range emails {
		email = strings.TrimSpace(email)
		if email == "" || seen[email] {
			continue
		}
		seen[email] = true
		results = append(results, email)
	}

	return results
}

package notify_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/notify"
	"app/secrets"
	"app/tests"
)

func TestSlackChannelPostsBlockKitToTheWebhook(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store := secrets.NewFake()
	store.Seed("a1demo-notifications", map[string]string{"SLACK_WEBHOOK_1": server.URL})
	router := notify.New(notify.Config{}, store)

	err := router.Send(t.Context(), notify.Target{
		Kind:       "slack",
		Name:       "Platform alerts",
		SecretKey:  "a1demo-notifications",
		SecretName: "SLACK_WEBHOOK_1",
	}, notify.Message{
		Title: "crashy · dev: deployment failed",
		Body:  "Image could not be pulled",
		URL:   "http://localhost/tenants/a1demo",
	})
	if err != nil {
		t.Fatal(err)
	}

	if text, _ := received["text"].(string); !strings.Contains(text, "deployment failed") {
		t.Errorf("slack text is %q", text)
	}
	blocks, ok := received["blocks"].([]any)
	if !ok || len(blocks) < 2 {
		t.Fatalf("expected block kit blocks, got %#v", received["blocks"])
	}
}

func TestSlackURLRewriteSendsTestMessagesToTheHostCatcher(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store := secrets.NewFake()
	store.Seed("a1demo-notifications", map[string]string{"SLACK_WEBHOOK_1": "http://webhook-catcher:8080/slack-a1demo"})
	router := notify.New(notify.Config{SlackURLRewrite: "http://webhook-catcher:8080=" + server.URL}, store)

	if err := router.Send(t.Context(), notify.Target{
		Kind:       "slack",
		Name:       "Platform alerts",
		SecretKey:  "a1demo-notifications",
		SecretName: "SLACK_WEBHOOK_1",
	}, notify.Message{Title: "test", Body: "test"}); err != nil {
		t.Fatal(err)
	}
}

func TestEmailChannelUsesTheFrameworkMailer(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	router := notify.New(notify.Config{}, secrets.NewFake())

	err := router.Send(client.Context(), notify.Target{
		Kind:   "email",
		Name:   "On call",
		Emails: []string{"team-a1demo@dev.local"},
	}, notify.Message{
		Title: "Deployment failed",
		Body:  "crashy · dev failed",
		URL:   "http://localhost/tenants/a1demo",
	})
	if err != nil {
		t.Fatal(err)
	}

	emails.AssertSent(func(_ mail.Message, email *mail.Email) bool {
		return email.HasTo("team-a1demo@dev.local") &&
			email.Subject == "Deployment failed" &&
			strings.Contains(email.Text, "crashy · dev failed") &&
			strings.Contains(email.Text, "http://localhost/tenants/a1demo")
	})
}

func TestDispatchRoutesResourceChangesOnlyToChannelsThatAcceptThem(t *testing.T) {
	client := tests.New(t)
	tenant := client.Create(factories.Tenant)

	on := models.NewNotificationChannel(tenant.ID, models.ChannelEmail, "Resource ops")
	on.Emails = db.NewJSON([]string{"ops@dev.local"})
	on.Categories = db.NewJSON(models.NotificationCategories{
		Deployments: "off", Alerts: "off", EnvironmentChanges: "off", ResourceChanges: "on",
	})
	if err := model.Create(client.Context(), &on); err != nil {
		t.Fatal(err)
	}

	off := models.NewNotificationChannel(tenant.ID, models.ChannelEmail, "Alerts only")
	off.Emails = db.NewJSON([]string{"alerts@dev.local"})
	off.Categories = db.NewJSON(models.NotificationCategories{
		Deployments: "off", Alerts: "on", EnvironmentChanges: "off", ResourceChanges: "off",
	})
	if err := model.Create(client.Context(), &off); err != nil {
		t.Fatal(err)
	}

	fake := notify.NewFake()
	err := notify.Dispatch(client.Context(), fake, tenant.ID, notify.Event{
		Category: notify.CategoryResource,
		Message:  notify.Message{Title: "Database attached to payments-api · dev"},
	})
	if err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if len(sent) != 1 || sent[0].Target.Name != "Resource ops" {
		t.Fatalf("sent notifications are %+v, want only the resource-changes channel", sent)
	}
	if sent[0].Message.Title != "Database attached to payments-api · dev" {
		t.Errorf("message title is %q", sent[0].Message.Title)
	}
}

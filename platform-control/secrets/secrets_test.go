package secrets

import (
	"context"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestFakeStorePutsMergesNamesAndDeletes(t *testing.T) {
	ctx := context.Background()
	store := NewFake()

	if err := store.Put(ctx, "payments-api-dev", map[string]string{"STRIPE_KEY": "sk_one"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "payments-api-dev", map[string]string{"STRIPE_KEY": "sk_two", "OTHER": "x"}); err != nil {
		t.Fatal(err)
	}

	names, err := store.Names(ctx, "payments-api-dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("names are %v, want two entries", names)
	}
	if _, ok := names["STRIPE_KEY"]; !ok {
		t.Error("STRIPE_KEY is missing")
	}
	if got, _ := store.SeedValue("payments-api-dev", "STRIPE_KEY"); got != "sk_two" {
		t.Errorf("value is %q, want sk_two", got)
	}

	if err := store.Delete(ctx, "payments-api-dev", "STRIPE_KEY"); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.SeedValue("payments-api-dev", "STRIPE_KEY"); ok {
		t.Error("STRIPE_KEY should be deleted")
	}
	if _, ok := store.SeedValue("payments-api-dev", "OTHER"); !ok {
		t.Error("OTHER should remain")
	}
}

func TestKubeStoreWritesLabelsUpdatesAndHidesValuesFromNames(t *testing.T) {
	ctx := context.Background()
	client := fake.NewClientset()
	store := newKubeWithClient(Config{Namespace: "platform-secret-store"}, client)

	if err := store.Put(ctx, "payments-api-dev", map[string]string{"STRIPE_KEY": "sk_one"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "payments-api-dev", map[string]string{"DATABASE_URL": "postgres://db"}); err != nil {
		t.Fatal(err)
	}

	secret, err := client.CoreV1().Secrets("platform-secret-store").Get(ctx, "payments-api-dev", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := secret.Labels[managedByLabel]; got != managedByValue {
		t.Errorf("label is %q, want %q", got, managedByValue)
	}
	if got := string(secret.Data["STRIPE_KEY"]); got != "sk_one" {
		t.Errorf("STRIPE_KEY is %q, want sk_one", got)
	}
	if _, ok := secret.Data["DATABASE_URL"]; !ok {
		t.Error("DATABASE_URL was not merged into the Secret")
	}

	names, err := store.Names(ctx, "payments-api-dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("names are %v, want two entries", names)
	}
	for name, updated := range names {
		if updated.IsZero() {
			t.Errorf("%s has no update time", name)
		}
	}

	if err := store.Delete(ctx, "payments-api-dev", "STRIPE_KEY"); err != nil {
		t.Fatal(err)
	}
	secret, err = client.CoreV1().Secrets("platform-secret-store").Get(ctx, "payments-api-dev", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := secret.Data["STRIPE_KEY"]; ok {
		t.Error("STRIPE_KEY should be deleted")
	}
	if _, ok := secret.Data["DATABASE_URL"]; !ok {
		t.Error("DATABASE_URL should remain")
	}

	if err := store.Delete(ctx, "payments-api-dev", "DATABASE_URL"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CoreV1().Secrets("platform-secret-store").Get(ctx, "payments-api-dev", metav1.GetOptions{}); err == nil {
		t.Error("the Secret should be removed when its last value is deleted")
	}
}

func TestKubeStoreReportsMissingSecretsAsEmpty(t *testing.T) {
	ctx := context.Background()
	client := fake.NewClientset()
	store := newKubeWithClient(Config{Namespace: "platform-secret-store"}, client)

	names, err := store.Names(ctx, "sandbox-hello-django-dev")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Fatalf("names are %v, want none", names)
	}

	if err := store.Delete(ctx, "sandbox-hello-django-dev", "MISSING"); err != nil {
		t.Fatalf("deleting from a missing entry returned %v", err)
	}
}

func TestKubeUpdateTimesAreRecordedPerName(t *testing.T) {
	ctx := context.Background()
	client := fake.NewClientset()
	store := newKubeWithClient(Config{Namespace: "platform-secret-store"}, client)

	if err := store.Put(ctx, "key", map[string]string{"A": "1"}); err != nil {
		t.Fatal(err)
	}
	first, err := store.Names(ctx, "key")
	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(2 * time.Millisecond)
	if err := store.Put(ctx, "key", map[string]string{"B": "2"}); err != nil {
		t.Fatal(err)
	}
	second, err := store.Names(ctx, "key")
	if err != nil {
		t.Fatal(err)
	}

	if !second["B"].After(second["A"]) {
		t.Errorf("B update time %v is not after A update time %v", second["B"], second["A"])
	}
	if !second["A"].Equal(first["A"]) {
		t.Errorf("A update time changed from %v to %v", first["A"], second["A"])
	}
}

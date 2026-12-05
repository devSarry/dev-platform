package identity_test

import (
	"testing"

	"go.laravel.com/config"

	"app/identity"
	"app/services"
)

func TestStaticProviderLoadsTheDevelopmentIdentities(t *testing.T) {
	provider, err := identity.New(config.NewEnv(map[string]string{"APP_ENV": "testing"}))
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != identity.ProviderStatic {
		t.Fatalf("provider is %q, want %q", provider.Name(), identity.ProviderStatic)
	}

	static, ok := provider.(*identity.Static)
	if !ok {
		t.Fatalf("provider is %T, want *identity.Static", provider)
	}

	users := static.Users()
	if len(users) != 5 {
		t.Fatalf("loaded %d identities, want 5", len(users))
	}

	alice, ok := static.Find("dev-alice")
	if !ok {
		t.Fatal("dev-alice is missing")
	}
	if alice.Email != "alice@dev.local" || alice.Name != "Alice Owner" {
		t.Errorf("alice is %+v, want alice@dev.local / Alice Owner", alice)
	}
	if len(alice.Groups) != 2 || alice.Groups[0] != "plat-payments-owner" {
		t.Errorf("alice's groups are %v, want the payments and sandbox owner groups", alice.Groups)
	}

	if _, ok := static.Find("nobody"); ok {
		t.Error("found an identity that isn't in the file")
	}
}

func TestTheStaticProviderRefusesProduction(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "production", "IDENTITY_PROVIDER": "static"})

	if _, err := identity.New(env); err == nil {
		t.Fatal("building the static provider in production succeeded, want an error")
	}
}

func TestBuildingServicesRefusesTheStaticProviderInProduction(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "production", "IDENTITY_PROVIDER": "static"})

	defer func() {
		if recover() == nil {
			t.Fatal("building services in production succeeded, want a panic")
		}
	}()

	services.New(env, nil)
}

func TestDevelopmentIdentitiesAreRejectedOutsideLocalAndTesting(t *testing.T) {
	cases := []struct {
		env     config.Environment
		id      string
		wantErr bool
	}{
		{config.Production, "dev-eve", true},
		{config.Staging, "dev-alice", true},
		{config.Testing, "dev-eve", false},
		{config.Local, "dev-alice", false},
		{config.Production, "entra-user-1", false},
	}

	for _, tc := range cases {
		err := identity.Allowed(tc.env, identity.Principal{ID: tc.id})
		if got := err != nil; got != tc.wantErr {
			t.Errorf("Allowed(%q, %q) error is %v, want error %v", tc.env, tc.id, err, tc.wantErr)
		}
	}
}

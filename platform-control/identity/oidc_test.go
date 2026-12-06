package identity_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"

	"app/identity"
)

const (
	testClientID    = "platform-control"
	testKeyID       = "test-key"
	testRedirectURL = "http://localhost:8000/auth/callback"
)

func TestBeginBuildsAnAuthorizationURLWithPKCE(t *testing.T) {
	fake := newFakeIssuer(t, validClaims)
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}

	location, err := url.Parse(flow.URL)
	if err != nil {
		t.Fatal(err)
	}
	query := location.Query()

	if got := query.Get("state"); got != flow.State {
		t.Errorf("state is %q, want %q", got, flow.State)
	}
	if got := query.Get("nonce"); got != flow.Nonce {
		t.Errorf("nonce is %q, want %q", got, flow.Nonce)
	}
	if got := query.Get("code_challenge_method"); got != "S256" {
		t.Errorf("code challenge method is %q, want S256", got)
	}
	if got := query.Get("code_challenge"); got == "" {
		t.Error("the authorization URL has no code challenge")
	}
	if got := query.Get("redirect_uri"); got != testRedirectURL {
		t.Errorf("redirect_uri is %q, want %q", got, testRedirectURL)
	}
	if !strings.Contains(query.Get("scope"), oidc.ScopeOpenID) {
		t.Errorf("scope is %q, want it to include openid", query.Get("scope"))
	}
}

func TestCompleteReturnsThePrincipal(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		claims["oid"] = "entra-object-id"

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	principal, err := provider.Complete(context.Background(), flow, "code-1", flow.State)
	if err != nil {
		t.Fatal(err)
	}

	if principal.ID != "entra-object-id" {
		t.Errorf("id is %q, want the oid claim", principal.ID)
	}
	if principal.Email != "alice@dev.local" {
		t.Errorf("email is %q, want alice@dev.local", principal.Email)
	}
	if principal.Name != "Alice Owner" {
		t.Errorf("name is %q, want Alice Owner", principal.Name)
	}
	if principal.Provider != identity.ProviderKeycloak {
		t.Errorf("provider is %q, want keycloak", principal.Provider)
	}
	if want := []string{"plat-payments-owner", "plat-payments-viewer"}; !slices.Equal(principal.Groups, want) {
		t.Errorf("groups are %v, want %v", principal.Groups, want)
	}
}

func TestCompleteFallsBackToTheSubjectAndPreferredUsername(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		delete(claims, "email")

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderEntra)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	principal, err := provider.Complete(context.Background(), flow, "code-1", flow.State)
	if err != nil {
		t.Fatal(err)
	}

	if principal.ID != "user-1" {
		t.Errorf("id is %q, want the sub claim", principal.ID)
	}
	if principal.Email != "alice@dev.local" {
		t.Errorf("email is %q, want the preferred_username claim", principal.Email)
	}
}

func TestCompleteRejectsAMismatchedState(t *testing.T) {
	fake := newFakeIssuer(t, validClaims)
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}

	_, err = provider.Complete(context.Background(), flow, "code-1", "not-the-state")
	if !errors.Is(err, identity.ErrStateMismatch) {
		t.Fatalf("error is %v, want ErrStateMismatch", err)
	}
}

func TestCompleteRejectsAMismatchedNonce(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		claims["nonce"] = "another-nonce"

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	_, err = provider.Complete(context.Background(), flow, "code-1", flow.State)
	if !errors.Is(err, identity.ErrNonceMismatch) {
		t.Fatalf("error is %v, want ErrNonceMismatch", err)
	}
}

func TestCompleteRejectsAnInvalidSignature(t *testing.T) {
	signingKey := newRSAKey(t)
	publishedKey := newRSAKey(t)

	fake := newFakeIssuerWithKeys(t, signingKey, &publishedKey.PublicKey, validClaims)
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	if _, err := provider.Complete(context.Background(), flow, "code-1", flow.State); err == nil {
		t.Fatal("a token signed with another key was accepted")
	}
}

func TestCompleteRejectsAnotherAudience(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		claims["aud"] = "another-client"

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	if _, err := provider.Complete(context.Background(), flow, "code-1", flow.State); err == nil {
		t.Fatal("a token for another audience was accepted")
	}
}

func TestCompleteRejectsAnExpiredToken(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		claims["exp"] = time.Now().Add(-time.Hour).Unix()

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderKeycloak)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	_, err = provider.Complete(context.Background(), flow, "code-1", flow.State)
	if err == nil {
		t.Fatal("an expired token was accepted")
	}
	var expired *oidc.TokenExpiredError
	if !errors.As(err, &expired) {
		t.Fatalf("error is %v, want TokenExpiredError", err)
	}
}

func TestCompleteReportsGroupOverage(t *testing.T) {
	fake := newFakeIssuer(t, func(issuer, nonce string) map[string]any {
		claims := validClaims(issuer, nonce)
		delete(claims, "groups")
		claims["_claim_names"] = map[string]string{"groups": "src1"}
		claims["_claim_sources"] = map[string]any{"src1": map[string]any{"endpoint": issuer + "/graph"}}

		return claims
	})
	provider := newOIDCProvider(t, fake.URL, identity.ProviderEntra)

	flow, err := provider.Begin()
	if err != nil {
		t.Fatal(err)
	}
	fake.nonce = flow.Nonce

	_, err = provider.Complete(context.Background(), flow, "code-1", flow.State)
	if !errors.Is(err, identity.ErrGroupOverage) {
		t.Fatalf("error is %v, want ErrGroupOverage", err)
	}
	if !strings.Contains(err.Error(), "group overage: Microsoft Graph lookup not implemented yet") {
		t.Errorf("error is %q, want it to explain the missing Graph lookup", err)
	}
}

func validClaims(issuer, nonce string) map[string]any {
	return map[string]any{
		"iss":                issuer,
		"aud":                testClientID,
		"sub":                "user-1",
		"exp":                time.Now().Add(5 * time.Minute).Unix(),
		"iat":                time.Now().Unix(),
		"nonce":              nonce,
		"email":              "alice@dev.local",
		"preferred_username": "alice@dev.local",
		"name":               "Alice Owner",
		"groups":             []string{"/plat-payments-owner", "plat-payments-viewer", "/plat-payments-owner"},
	}
}

func newOIDCProvider(t *testing.T, issuer, name string) *identity.OIDC {
	t.Helper()

	provider, err := identity.NewOIDC(identity.OIDCConfig{
		Issuer:          issuer,
		ClientID:        testClientID,
		ClientSecret:    "secret",
		RedirectURL:     testRedirectURL,
		ProviderName:    name,
		TrustGroupNames: name == identity.ProviderKeycloak,
	})
	if err != nil {
		t.Fatal(err)
	}

	return provider
}

type fakeIssuer struct {
	*httptest.Server

	nonce  string
	claims func(issuer, nonce string) map[string]any
	signer jose.Signer
	jwks   []byte
}

func newFakeIssuer(t *testing.T, claims func(issuer, nonce string) map[string]any) *fakeIssuer {
	t.Helper()

	key := newRSAKey(t)

	return newFakeIssuerWithKeys(t, key, &key.PublicKey, claims)
}

func newFakeIssuerWithKeys(t *testing.T, signingKey *rsa.PrivateKey, publishedKey *rsa.PublicKey, claims func(issuer, nonce string) map[string]any) *fakeIssuer {
	t.Helper()

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: signingKey},
		(&jose.SignerOptions{}).WithHeader(jose.HeaderKey("kid"), testKeyID),
	)
	if err != nil {
		t.Fatal(err)
	}

	jwks, err := json.Marshal(map[string]any{
		"keys": []jose.JSONWebKey{{
			Key:       publishedKey,
			KeyID:     testKeyID,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeIssuer{claims: claims, signer: signer, jwks: jwks}
	mux := http.NewServeMux()
	fake.Server = httptest.NewServer(mux)
	t.Cleanup(fake.Server.Close)

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{
			"issuer":                                fake.URL,
			"authorization_endpoint":                fake.URL + "/authorize",
			"token_endpoint":                        fake.URL + "/token",
			"jwks_uri":                              fake.URL + "/keys",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post"},
		})
	})

	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fake.jwks)
	})

	mux.HandleFunc("/token", func(w http.ResponseWriter, _ *http.Request) {
		payload, err := json.Marshal(fake.claims(fake.URL, fake.nonce))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}
		signature, err := fake.signer.Sign(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}
		idToken, err := signature.CompactSerialize()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		writeJSON(t, w, map[string]any{
			"access_token": "access-token",
			"token_type":   "Bearer",
			"expires_in":   300,
			"id_token":     idToken,
		})
	})

	return fake
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Error(err)
	}
}

func newRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.laravel.com/config"
	"golang.org/x/oauth2"
)

const (
	ProviderKeycloak = "keycloak"
	ProviderEntra    = "entra"
)

var (
	ErrStateMismatch = errors.New("identity: the sign-in state does not match")
	ErrNonceMismatch = errors.New("identity: the id token nonce does not match")
	ErrGroupOverage  = errors.New("identity: group overage: Microsoft Graph lookup not implemented yet")
)

type OIDCConfig struct {
	Issuer          string
	ClientID        string
	ClientSecret    string
	RedirectURL     string
	ProviderName    string
	GroupsClaim     string
	Scopes          []string
	TrustGroupNames bool
}

// OIDC signs people in through any OpenID Connect authorization server. The
// configured provider name (keycloak or entra) is what group mappings refer to.
type OIDC struct {
	config   OIDCConfig
	oauth2   *oauth2.Config
	verifier *oidc.IDTokenVerifier
	label    string
}

func oidcFromEnv(env *config.Env) (*OIDC, error) {
	name := strings.ToLower(env.String("OIDC_PROVIDER_NAME", ProviderKeycloak))
	if name != ProviderKeycloak && name != ProviderEntra {
		return nil, fmt.Errorf("identity: OIDC_PROVIDER_NAME is %q, expected %q or %q", name, ProviderKeycloak, ProviderEntra)
	}

	return NewOIDC(OIDCConfig{
		Issuer:          env.String("OIDC_ISSUER", ""),
		ClientID:        env.String("OIDC_CLIENT_ID", ""),
		ClientSecret:    env.String("OIDC_CLIENT_SECRET", ""),
		RedirectURL:     env.String("OIDC_REDIRECT_URL", ""),
		ProviderName:    name,
		GroupsClaim:     env.String("OIDC_GROUPS_CLAIM", "groups"),
		Scopes:          strings.Fields(env.String("OIDC_SCOPES", "openid email profile")),
		TrustGroupNames: env.Bool("OIDC_TRUST_GROUP_NAMES", name == ProviderKeycloak),
	})
}

func NewOIDC(cfg OIDCConfig) (*OIDC, error) {
	if cfg.Issuer == "" {
		return nil, errors.New("identity: OIDC_ISSUER is required")
	}
	if cfg.ClientID == "" {
		return nil, errors.New("identity: OIDC_CLIENT_ID is required")
	}
	if cfg.ClientSecret == "" {
		return nil, errors.New("identity: OIDC_CLIENT_SECRET is required")
	}
	if cfg.RedirectURL == "" {
		return nil, errors.New("identity: OIDC_REDIRECT_URL is required")
	}
	if cfg.ProviderName == "" {
		cfg.ProviderName = ProviderKeycloak
	}
	if cfg.ProviderName != ProviderKeycloak && cfg.ProviderName != ProviderEntra {
		return nil, fmt.Errorf("identity: unknown OIDC provider name %q (expected %q or %q)", cfg.ProviderName, ProviderKeycloak, ProviderEntra)
	}
	if cfg.GroupsClaim == "" {
		cfg.GroupsClaim = "groups"
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{oidc.ScopeOpenID, "email", "profile"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	discovered, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("identity: discovering %s: %w", cfg.Issuer, err)
	}

	return &OIDC{
		config: cfg,
		oauth2: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     discovered.Endpoint(),
			Scopes:       cfg.Scopes,
		},
		verifier: discovered.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		label:    strings.ToUpper(cfg.ProviderName[:1]) + cfg.ProviderName[1:],
	}, nil
}

func (o *OIDC) Name() string {
	return ProviderOIDC
}

// ProviderName is the group_mappings provider, such as keycloak or entra.
func (o *OIDC) ProviderName() string {
	return o.config.ProviderName
}

func (o *OIDC) Label() string {
	return o.label
}

// Flow is the state a sign-in keeps in the session until the provider returns.
type Flow struct {
	State        string `json:"state"`
	Nonce        string `json:"nonce"`
	CodeVerifier string `json:"code_verifier"`
	URL          string `json:"-"`
}

func (o *OIDC) Begin() (Flow, error) {
	state, err := randomToken()
	if err != nil {
		return Flow{}, err
	}
	nonce, err := randomToken()
	if err != nil {
		return Flow{}, err
	}
	verifier, err := randomToken()
	if err != nil {
		return Flow{}, err
	}

	flow := Flow{State: state, Nonce: nonce, CodeVerifier: verifier}
	flow.URL = o.oauth2.AuthCodeURL(state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier),
	)

	return flow, nil
}

func (o *OIDC) Complete(ctx context.Context, flow Flow, code, state string) (Principal, error) {
	if flow.State == "" || subtle.ConstantTimeCompare([]byte(flow.State), []byte(state)) != 1 {
		return Principal{}, ErrStateMismatch
	}
	if code == "" {
		return Principal{}, errors.New("identity: the provider returned no authorization code")
	}

	token, err := o.oauth2.Exchange(ctx, code, oauth2.VerifierOption(flow.CodeVerifier))
	if err != nil {
		return Principal{}, fmt.Errorf("identity: exchanging the authorization code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return Principal{}, errors.New("identity: the token response has no id_token")
	}

	idToken, err := o.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return Principal{}, fmt.Errorf("identity: verifying the id token: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(flow.Nonce)) != 1 {
		return Principal{}, ErrNonceMismatch
	}

	var claims idTokenClaims
	if err := idToken.Claims(&claims); err != nil {
		return Principal{}, fmt.Errorf("identity: reading the id token claims: %w", err)
	}
	var rawClaims map[string]any
	if err := idToken.Claims(&rawClaims); err != nil {
		return Principal{}, fmt.Errorf("identity: reading the id token claims: %w", err)
	}
	if err := o.groupOverage(claims.ClaimNames); err != nil {
		return Principal{}, err
	}

	id := claims.OID
	if id == "" {
		id = idToken.Subject
	}
	if id == "" {
		return Principal{}, errors.New("identity: the id token has no subject")
	}

	email := claims.Email
	if email == "" {
		email = claims.PreferredUsername
	}

	groups := o.groups(rawClaims)

	return Principal{
		ID:              id,
		Email:           email,
		Name:            claims.Name,
		Groups:          groups,
		Provider:        o.config.ProviderName,
		trustGroupNames: o.config.TrustGroupNames,
	}, nil
}

type idTokenClaims struct {
	OID               string            `json:"oid"`
	Email             string            `json:"email"`
	PreferredUsername string            `json:"preferred_username"`
	Name              string            `json:"name"`
	ClaimNames        map[string]string `json:"_claim_names"`
}

func (o *OIDC) groups(claims map[string]any) []string {
	values, ok := claims[o.config.GroupsClaim].([]any)
	if !ok {
		return []string{}
	}

	groups := make([]string, 0, len(values))
	for _, value := range values {
		group, ok := value.(string)
		if !ok {
			continue
		}
		group = strings.TrimPrefix(group, "/")
		if group != "" && !contains(groups, group) {
			groups = append(groups, group)
		}
	}

	return groups
}

func (o *OIDC) groupOverage(claimNames map[string]string) error {
	if _, ok := claimNames[o.config.GroupsClaim]; ok {
		return ErrGroupOverage
	}

	return nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("identity: generating a sign-in secret: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

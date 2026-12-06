package provisioning

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// ErrInvalidRequest reports a request the provisioner refuses to act on.
var ErrInvalidRequest = errors.New("provisioning: invalid request")

var (
	namePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])$`)
	// Bucket names may also contain dots and underscores, but may not start or
	// end with them.
	bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*[a-z0-9]$`)
)

// namespace returns the environment namespace, checking it is a safe identifier.
func (r Request) namespace() (string, error) {
	namespace := r.Namespace
	if namespace == "" {
		namespace = r.Tenant + "-" + r.App + "-" + r.Environment
	}
	if err := validateName(namespace, 63); err != nil {
		return "", fmt.Errorf("%w: namespace %q: %v", ErrInvalidRequest, namespace, err)
	}

	return namespace, nil
}

// identifier turns a namespace into a Postgres identifier by replacing hyphens.
func identifier(namespace string) (string, error) {
	name := strings.ReplaceAll(namespace, "-", "_")
	if len(name) > 63 {
		return "", fmt.Errorf("%w: %q is longer than 63 characters", ErrInvalidRequest, namespace)
	}

	return name, nil
}

func bucketName(namespace string) (string, error) {
	if len(namespace) < 3 || len(namespace) > 63 || !bucketPattern.MatchString(namespace) {
		return "", fmt.Errorf("%w: %q is not a valid bucket name", ErrInvalidRequest, namespace)
	}

	return namespace, nil
}

func validateName(name string, max int) error {
	if len(name) < 3 {
		return errors.New("must be at least 3 characters")
	}
	if len(name) > max {
		return fmt.Errorf("must be at most %d characters", max)
	}
	if !namePattern.MatchString(name) {
		return errors.New("must use lowercase letters, digits and hyphens, and start and end with a letter or digit")
	}

	return nil
}

// emailAddress builds the sender address for an environment.
func emailAddress(tenant, app, domain string) (string, error) {
	if err := validateName(tenant, 63); err != nil {
		return "", fmt.Errorf("%w: tenant %q: %v", ErrInvalidRequest, tenant, err)
	}
	if err := validateName(app, 63); err != nil {
		return "", fmt.Errorf("%w: app %q: %v", ErrInvalidRequest, app, err)
	}

	return app + "@" + tenant + "." + domain, nil
}

func newPassword() (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("provisioning: generate password: %w", err)
	}

	return hex.EncodeToString(secret), nil
}

// splitHostPort splits host:port, filling in the service's default port when
// the configured address omits one.
func splitHostPort(address, defaultPort string) (string, string, error) {
	host, port, err := net.SplitHostPort(address)
	if err == nil {
		return host, port, nil
	}

	if strings.Contains(address, ":") {
		return "", "", fmt.Errorf("provisioning: invalid address %q", address)
	}

	return address, defaultPort, nil
}

func joinHostPort(address, defaultPort string) (string, error) {
	host, port, err := splitHostPort(address, defaultPort)
	if err != nil {
		return "", err
	}

	return net.JoinHostPort(host, port), nil
}

func serviceURL(scheme, username, password, address, defaultPort string) (string, error) {
	hostPort, err := joinHostPort(address, defaultPort)
	if err != nil {
		return "", err
	}

	return scheme + "://" + url.UserPassword(username, password).String() + "@" + hostPort, nil
}

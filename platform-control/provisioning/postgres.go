package provisioning

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// localDatabase provisions a role and database on the shared local Postgres
// server, standing in for one Cloud SQL instance per tier.
type localDatabase struct {
	config Config
}

// NewLocalDatabase builds the Postgres adapter that acts on the Compose service.
func NewLocalDatabase(config Config) Provisioner {
	return &localDatabase{config: config}
}

// Provision creates the environment's role and database, or refreshes the role
// password when they already exist.
func (d *localDatabase) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}

	name, err := identifier(namespace)
	if err != nil {
		return Provisioned{}, err
	}

	password, err := newPassword()
	if err != nil {
		return Provisioned{}, err
	}

	conn, err := pgx.Connect(ctx, d.config.PostgresAdminURL)
	if err != nil {
		return Provisioned{}, fmt.Errorf("provisioning: connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	if err := ensureRole(ctx, conn, name, password); err != nil {
		return Provisioned{}, err
	}
	if err := ensureDatabase(ctx, conn, name); err != nil {
		return Provisioned{}, err
	}

	engine, err := postgresEngine(ctx, conn)
	if err != nil {
		return Provisioned{}, err
	}

	return d.provisioned(name, password, engine)
}

// Rotate issues a new password for the environment's role.
func (d *localDatabase) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return d.Provision(ctx, request)
}

// Deprovision terminates open connections, then drops the database and role.
func (d *localDatabase) Deprovision(ctx context.Context, request Request) error {
	namespace, err := request.namespace()
	if err != nil {
		return err
	}

	name, err := identifier(namespace)
	if err != nil {
		return err
	}

	conn, err := pgx.Connect(ctx, d.config.PostgresAdminURL)
	if err != nil {
		return fmt.Errorf("provisioning: connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, name); err != nil {
		return fmt.Errorf("provisioning: terminate connections to %s: %w", name, err)
	}

	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(ctx, `DROP DATABASE IF EXISTS `+quoted); err != nil {
		return fmt.Errorf("provisioning: drop database %s: %w", name, err)
	}
	if _, err := conn.Exec(ctx, `DROP ROLE IF EXISTS `+quoted); err != nil {
		return fmt.Errorf("provisioning: drop role %s: %w", name, err)
	}

	return nil
}

func ensureRole(ctx context.Context, conn *pgx.Conn, name, password string) error {
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)`, name).Scan(&exists); err != nil {
		return fmt.Errorf("provisioning: inspect role %s: %w", name, err)
	}

	quoted := pgx.Identifier{name}.Sanitize()
	if !exists {
		if _, err := conn.Exec(ctx, `CREATE ROLE `+quoted+` LOGIN`); err != nil {
			return fmt.Errorf("provisioning: create role %s: %w", name, err)
		}
	}

	_, err := conn.Exec(ctx, `ALTER ROLE `+quoted+` WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD `+quoteLiteral(password))
	if err != nil {
		return fmt.Errorf("provisioning: set password for role %s: %w", name, err)
	}

	return nil
}

func ensureDatabase(ctx context.Context, conn *pgx.Conn, name string) error {
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return fmt.Errorf("provisioning: inspect database %s: %w", name, err)
	}

	quoted := pgx.Identifier{name}.Sanitize()
	if !exists {
		if _, err := conn.Exec(ctx, `CREATE DATABASE `+quoted+` OWNER `+quoted); err != nil {
			return fmt.Errorf("provisioning: create database %s: %w", name, err)
		}
	}

	for _, statement := range []string{
		`ALTER DATABASE ` + quoted + ` OWNER TO ` + quoted,
		`REVOKE CONNECT ON DATABASE ` + quoted + ` FROM PUBLIC`,
		`GRANT CONNECT ON DATABASE ` + quoted + ` TO ` + quoted,
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			return fmt.Errorf("provisioning: configure database %s: %w", name, err)
		}
	}

	return nil
}

func postgresEngine(ctx context.Context, conn *pgx.Conn) (string, error) {
	var version string
	if err := conn.QueryRow(ctx, `SELECT current_setting('server_version_num')`).Scan(&version); err != nil {
		return "", fmt.Errorf("provisioning: read postgres version: %w", err)
	}

	number, err := strconv.Atoi(version)
	if err != nil {
		return "Postgres", nil
	}

	return fmt.Sprintf("Postgres %d", number/10000), nil
}

func (d *localDatabase) provisioned(name, password, engine string) (Provisioned, error) {
	host, port, err := splitHostPort(d.config.PostgresHost, "5432")
	if err != nil {
		return Provisioned{}, err
	}
	hostPort, err := joinHostPort(d.config.PostgresHost, "5432")
	if err != nil {
		return Provisioned{}, err
	}
	databaseURL := "postgres://" + url.UserPassword(name, password).String() + "@" + hostPort + "/" + name + "?sslmode=disable"

	return Provisioned{
		Env: map[string]string{
			"DB_CONNECTION": "pgsql",
			"DB_HOST":       host,
			"DB_PORT":       port,
			"DB_DATABASE":   name,
			"DB_USERNAME":   name,
		},
		Secrets: map[string]string{
			"DB_PASSWORD":  password,
			"DATABASE_URL": databaseURL,
		},
		Summary: map[string]string{
			"Engine":   engine,
			"Host":     hostPort,
			"Database": name,
			"Username": name,
		},
	}, nil
}

func quoteLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

package provisioning

import (
	"context"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestPostgresProvisionRotateDeprovision(t *testing.T) {
	cfg := testConfig()
	admin := skipUnlessPostgres(t, cfg)
	database := NewLocalDatabase(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	request := probeRequest("a")
	t.Cleanup(func() { database.Deprovision(context.Background(), request) })

	provisioned, err := database.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	host := hostOf(t, cfg.PostgresAdminURL)

	conn := connectAs(t, provisioned.Secrets["DATABASE_URL"], host)
	if _, err := conn.Exec(ctx, `CREATE TABLE probe (id int PRIMARY KEY, note text)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO probe (id, note) VALUES (1, 'first')`); err != nil {
		t.Fatal(err)
	}
	var note string
	if err := conn.QueryRow(ctx, `SELECT note FROM probe WHERE id = 1`).Scan(&note); err != nil {
		t.Fatal(err)
	}
	if note != "first" {
		t.Fatalf("note = %q", note)
	}
	firstPassword := provisioned.Secrets["DB_PASSWORD"]
	conn.Close(context.Background())

	second, err := database.Provision(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if second.Secrets["DB_PASSWORD"] == firstPassword {
		t.Fatal("Provision did not re-issue the password")
	}

	conn = connectAs(t, second.Secrets["DATABASE_URL"], host)
	if err := conn.QueryRow(ctx, `SELECT note FROM probe WHERE id = 1`).Scan(&note); err != nil {
		t.Fatal(err)
	}
	if note != "first" {
		t.Fatalf("data was lost after a second Provision: %q", note)
	}
	conn.Close(context.Background())

	if err := tryConnect(t, provisioned, host); err == nil {
		t.Fatal("the password replaced by Provision still authenticates")
	}

	rotated, err := database.Rotate(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Secrets["DB_PASSWORD"] == second.Secrets["DB_PASSWORD"] {
		t.Fatal("Rotate did not issue a new password")
	}
	if err := tryConnect(t, second, host); err == nil {
		t.Fatal("the rotated password still authenticates")
	}

	conn = connectAs(t, rotated.Secrets["DATABASE_URL"], host)
	if err := conn.QueryRow(ctx, `SELECT note FROM probe WHERE id = 1`).Scan(&note); err != nil {
		t.Fatal(err)
	}
	conn.Close(context.Background())

	if err := database.Deprovision(ctx, request); err != nil {
		t.Fatal(err)
	}

	var exists bool
	name := provisioned.Env["DB_DATABASE"]
	if err := admin.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatalf("database %s still exists after Deprovision", name)
	}

	if err := tryConnect(t, rotated, host); err == nil {
		t.Fatal("credentials still work after Deprovision")
	}

	if err := database.Deprovision(ctx, request); err != nil {
		t.Fatalf("Deprovision is not idempotent: %v", err)
	}
}

func TestPostgresEnvironmentsAreIsolated(t *testing.T) {
	cfg := testConfig()
	skipUnlessPostgres(t, cfg)
	database := NewLocalDatabase(cfg)
	ctx, cancel := probeContext()
	defer cancel()

	first := probeRequest("a")
	secondRequest := probeRequest("b")
	t.Cleanup(func() {
		database.Deprovision(context.Background(), first)
		database.Deprovision(context.Background(), secondRequest)
	})

	firstProvisioned, err := database.Provision(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	secondProvisioned, err := database.Provision(ctx, secondRequest)
	if err != nil {
		t.Fatal(err)
	}

	host := hostOf(t, cfg.PostgresAdminURL)
	conn := connectAs(t, firstProvisioned.Secrets["DATABASE_URL"], host)
	conn.Close(context.Background())
	conn = connectAs(t, secondProvisioned.Secrets["DATABASE_URL"], host)
	conn.Close(context.Background())

	otherDatabase := secondProvisioned.Env["DB_DATABASE"]
	crossed := dsnWithDatabase(t, firstProvisioned.Secrets["DATABASE_URL"], host, otherDatabase)
	if _, err := pgx.Connect(ctx, crossed); err == nil {
		t.Fatal("environment A's user connected to environment B's database")
	}
}

func skipUnlessPostgres(t *testing.T, cfg Config) *pgx.Conn {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 3*testTimeout())
	defer cancel()

	conn, err := pgx.Connect(ctx, cfg.PostgresAdminURL)
	if err != nil {
		t.Skipf("postgres is not reachable: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	return conn
}

func connectAs(t *testing.T, dsn, host string) *pgx.Conn {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout())
	defer cancel()

	conn, err := pgx.Connect(ctx, dsnWithHost(t, dsn, host))
	if err != nil {
		t.Fatalf("connect with provisioned credentials: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	return conn
}

func tryConnect(t *testing.T, provisioned Provisioned, host string) error {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout())
	defer cancel()

	conn, err := pgx.Connect(ctx, dsnWithHost(t, provisioned.Secrets["DATABASE_URL"], host))
	if err != nil {
		return err
	}
	conn.Close(context.Background())

	return nil
}

func hostOf(t *testing.T, rawURL string) string {
	t.Helper()

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}

	return parsed.Host
}

func dsnWithHost(t *testing.T, dsn, host string) string {
	t.Helper()

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Host = host

	return parsed.String()
}

func dsnWithDatabase(t *testing.T, dsn, host, database string) string {
	t.Helper()

	parsed, err := url.Parse(dsnWithHost(t, dsn, host))
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + database

	return parsed.String()
}

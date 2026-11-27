//go:build integration

package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006S5E7HistoryACLObserverEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S5_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL S5 efimero")
	}

	raw := os.Getenv("SEC006_S5_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_s5_coord" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" ||
		parsed.Query().Get("sslmode") != "disable" {
		t.Fatal("URL efimera no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	target := *parsed
	target.Path = "/sec006_s5_target_a"

	conn, err := pgx.Connect(ctx, target.String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())

	var marker, version string

	err = conn.QueryRow(ctx, `
		SELECT COALESCE(
			shobj_description(oid, 'pg_database'), ''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7AC_S5_EPHEMERAL_ONLY" {
		t.Fatal("base sin marcador efimero")
	}

	err = conn.QueryRow(ctx, `
		SHOW server_version_num
	`).Scan(&version)

	if err != nil || !strings.HasPrefix(version, "16") {
		t.Fatal("PostgreSQL 16 requerido")
	}

	t.Log("S5-E7C3 PASS: cluster efimero verificado")

	exec := func(sql string) {
		t.Helper()

		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	// Reproducir la estructura estricta de las
	// pruebas existentes de adopcion.
	exec(`
		CREATE TABLE public.sec006_schema_migrations (
			version integer PRIMARY KEY
				CHECK (version BETWEEN 16 AND 25),
			filename text NOT NULL UNIQUE,
			sha256 char(64) NOT NULL
				CHECK (sha256 ~ '^[0-9a-f]{64}$'),
			applied_at timestamptz NOT NULL
				DEFAULT now()
		)
	`)

	exec(`
		CREATE ROLE sec006_e7c3_probe
		NOLOGIN NOINHERIT NOSUPERUSER
		NOCREATEDB NOCREATEROLE
		NOREPLICATION NOBYPASSRLS
	`)

	assertAllowed := func(label string) {
		t.Helper()

		facts, err := observeAdoptionFacts(ctx, conn)

		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}

		if !facts.HistoryTableFound ||
			len(facts.History) != 0 {
			t.Fatalf("%s: historial no reconocido", label)
		}
	}

	assertDenied := func(label string) {
		t.Helper()

		_, err := observeAdoptionFacts(ctx, conn)

		if err == nil ||
			!strings.Contains(
				err.Error(),
				"historial con privilegios ajenos",
			) {
			t.Fatalf(
				"%s: ACL insegura no rechazada: %v",
				label, err,
			)
		}
	}

	assertAllowed("historial inicial")

	t.Log("S5-E7C3 PASS: estructura valida sin ACL externas")

	// Rechazo de INSERT a nivel de tabla.
	exec(`
		GRANT INSERT
		ON public.sec006_schema_migrations
		TO sec006_e7c3_probe
	`)

	assertDenied("GRANT INSERT")

	t.Log("S5-E7C3 PASS: GRANT INSERT externo rechazado")

	exec(`
		REVOKE INSERT
		ON public.sec006_schema_migrations
		FROM sec006_e7c3_probe
	`)

	assertAllowed("revocacion INSERT")

	// PostgreSQL admite ACL especificas por columna.
	// No deben pasar inadvertidas.
	exec(`
		GRANT UPDATE (filename)
		ON public.sec006_schema_migrations
		TO sec006_e7c3_probe
	`)

	assertDenied("GRANT UPDATE columna")

	t.Log("S5-E7C3 PASS: GRANT UPDATE de columna rechazado")

	exec(`
		REVOKE UPDATE (filename)
		ON public.sec006_schema_migrations
		FROM sec006_e7c3_probe
	`)

	assertAllowed("revocacion UPDATE columna")

	// PUBLIC representa a todos los principales.
	exec(`
		GRANT SELECT
		ON public.sec006_schema_migrations
		TO PUBLIC
	`)

	assertDenied("GRANT SELECT PUBLIC")

	t.Log("S5-E7C3 PASS: GRANT SELECT a PUBLIC rechazado")

	exec(`
		REVOKE SELECT
		ON public.sec006_schema_migrations
		FROM PUBLIC
	`)

	assertAllowed("ACL final")

	t.Log("S5-E7C3 PASS: ACL revocada restaura observacion")
}

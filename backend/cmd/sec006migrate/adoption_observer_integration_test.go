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

func TestSEC006AdoptionObservationEphemeral(t *testing.T) {
	if os.Getenv("SEC006_ADOPTION_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	raw := os.Getenv("SEC006_ADOPTION_TEST_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_adoption_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	conn, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())

	var marker string

	err = conn.QueryRow(ctx, `
		SELECT COALESCE(
			shobj_description(oid, 'pg_database'),
			''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7U_EPHEMERAL_ONLY" {
		t.Fatal("base efimera no verificada")
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("historial_ausente", func(t *testing.T) {
		facts, err := observeAdoptionFacts(ctx, conn)
		if err != nil {
			t.Fatal(err)
		}

		if facts.HistoryTableFound ||
			facts.BaselineVerified ||
			facts.DatabaseName != "sec006_adoption_probe" ||
			facts.SessionUser != "poliredi_owner" {
			t.Fatalf("observacion incorrecta: %+v", facts)
		}

		for _, role := range sec006ExpectedRoles {
			if facts.ClusterRoles[role.Name] {
				t.Fatalf(
					"rol inesperado: %s", role.Name,
				)
			}
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatalf("ausencia aceptada: %+v", report)
		}
	})

	_, err = conn.Exec(ctx, `
		CREATE TABLE public.sec006_schema_migrations (
			version integer PRIMARY KEY
				CHECK (version BETWEEN 16 AND 25),
			filename text NOT NULL UNIQUE,
			sha256 char(64) NOT NULL
				CHECK (sha256 ~ '^[0-9a-f]{64}$'),
			applied_at timestamptz NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("historial_vacio", func(t *testing.T) {
		facts, err := observeAdoptionFacts(ctx, conn)
		if err != nil {
			t.Fatal(err)
		}

		if !facts.HistoryTableFound ||
			len(facts.History) != 0 ||
			facts.BaselineVerified {
			t.Fatalf("observacion incorrecta: %+v", facts)
		}

		t.Log("PASS: historial vacio observado")
	})

	_, err = conn.Exec(ctx, `
		INSERT INTO public.sec006_schema_migrations
			(version, filename, sha256)
		VALUES ($1, $2, $3)
	`, plan[0].Number, plan[0].Filename, plan[0].SHA256)

	if err != nil {
		t.Fatal(err)
	}

	t.Run("historial_parcial_real", func(t *testing.T) {
		facts, err := observeAdoptionFacts(ctx, conn)
		if err != nil {
			t.Fatal(err)
		}

		if len(facts.History) != 1 ||
			facts.History[0].SHA256 != plan[0].SHA256 {
			t.Fatalf("lectura incorrecta: %+v", facts.History)
		}

		pending, err := pendingMigrations(
			plan, facts.History,
		)

		if err != nil || len(pending) != 9 {
			t.Fatalf(
				"pendientes=%d error=%v",
				len(pending), err,
			)
		}

		if facts.BaselineVerified {
			t.Fatal("baseline certificada sin evidencia")
		}

		t.Log("PASS: historial parcial observado")
	})

	_, err = conn.Exec(
		ctx,
		"CREATE ROLE poliredi_admin_executor NOLOGIN NOINHERIT",
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Run("rol_global_incompatible", func(t *testing.T) {
		facts, err := observeAdoptionFacts(ctx, conn)
		if err != nil {
			t.Fatal(err)
		}

		if !facts.ClusterRoles["poliredi_admin_executor"] {
			t.Fatal("rol global no detectado")
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatalf("rol incompatible aceptado: %+v", report)
		}

		found := false

		for _, blocker := range report.Blockers {
			if strings.Contains(
				blocker,
				"poliredi_admin_executor existe antes",
			) {
				found = true
			}
		}

		if !found {
			t.Fatalf(
				"conflicto no identificado: %+v",
				report.Blockers,
			)
		}

		t.Log("PASS: rol global incompatible detectado")
	})

	_, err = conn.Exec(ctx, `
		ALTER TABLE public.sec006_schema_migrations
		DROP COLUMN sha256
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("historial_malformado", func(t *testing.T) {
		_, err := observeAdoptionFacts(ctx, conn)

		if err == nil {
			t.Fatal("historial malformado aceptado")
		}

		t.Log("PASS: historial malformado rechazado")
	})
}

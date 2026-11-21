//go:build integration

package main

import (
	"context"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006BaselineCatalogEphemeral(t *testing.T) {
	if os.Getenv("SEC006_BASELINE_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	phase := os.Getenv("SEC006_BASELINE_PHASE")

	switch phase {
	case "empty", "complete", "damaged":
	default:
		t.Fatal("fase de prueba no autorizada")
	}

	raw := os.Getenv("SEC006_BASELINE_TEST_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_baseline_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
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
		marker != "SEC006_E3B3C7V_EPHEMERAL_ONLY" {
		t.Fatal("marcador efimero incorrecto")
	}

	facts, err := observeAdoptionWithBaseline(
		ctx, conn, repositoryRoot(),
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := phase == "complete"

	if facts.BaselineVerified != expected {
		t.Fatalf(
			"fase %s: baseline=%v, esperado=%v",
			phase,
			facts.BaselineVerified,
			expected,
		)
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	report := reviewAdoptionFacts(plan, facts)

	if report.Verdict != adoptionBlocked {
		t.Fatalf(
			"base sin historial obtuvo %s",
			report.Verdict,
		)
	}

	t.Logf(
		"PASS: fase %s baseline=%v y apply bloqueado",
		phase,
		facts.BaselineVerified,
	)
}

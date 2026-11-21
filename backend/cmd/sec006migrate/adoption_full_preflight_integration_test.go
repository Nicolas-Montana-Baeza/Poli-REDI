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

func TestSEC006FullPreflightEphemeral(t *testing.T) {
	if os.Getenv("SEC006_FULL_PREFLIGHT_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero autorizado")
	}

	phase := os.Getenv("SEC006_FULL_PREFLIGHT_PHASE")

	switch phase {
	case "empty", "baseline", "complete",
		"login", "extra", "damaged":
	default:
		t.Fatal("fase no autorizada")
	}

	raw := os.Getenv("SEC006_FULL_PREFLIGHT_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_real_migrations_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL no autorizada")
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
		marker != "SEC006_E3B3C7R_EPHEMERAL_ONLY" {
		t.Fatal("base efimera no verificada")
	}

	facts, err := observeAdoptionWithBaseline(
		ctx, conn, repositoryRoot(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !facts.RoleInventory.Complete {
		t.Fatal("inventario de roles incompleto")
	}

	expectedBaseline := phase != "empty" &&
		phase != "damaged"

	expectedApplied := phase == "complete" ||
		phase == "login" ||
		phase == "extra" ||
		phase == "damaged"

	if facts.BaselineVerified != expectedBaseline {
		t.Fatalf(
			"baseline=%t, esperado=%t",
			facts.BaselineVerified, expectedBaseline,
		)
	}

	if facts.HistoryTableFound != expectedApplied {
		t.Fatalf(
			"historial presente=%t, esperado=%t",
			facts.HistoryTableFound, expectedApplied,
		)
	}

	expectedCount := 0
	if expectedApplied {
		expectedCount = 10
	}

	if len(facts.History) != expectedCount {
		t.Fatalf(
			"historial=%d, esperado=%d",
			len(facts.History), expectedCount,
		)
	}

	for _, role := range sec006ExpectedRoles {
		attributes, known :=
			facts.RoleInventory.Roles[role.Name]

		if !known {
			t.Fatalf("rol desconocido: %s", role.Name)
		}

		if attributes.Exists != expectedApplied {
			t.Fatalf(
				"rol %s existe=%t, esperado=%t",
				role.Name,
				attributes.Exists,
				expectedApplied,
			)
		}

		if facts.ClusterRoles[role.Name] !=
			attributes.Exists {
			t.Fatalf(
				"inventarios contradictorios: %s",
				role.Name,
			)
		}
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	report := reviewAdoptionFacts(plan, facts)
	reasons := strings.Join(report.Blockers, "; ")

	switch phase {
	case "empty":
		if report.Verdict != adoptionBlocked ||
			!strings.Contains(
				reasons, "linea base",
			) {
			t.Fatalf("base vacia: %+v", report)
		}

	case "baseline":
		if report.Verdict != adoptionBlocked ||
			!strings.Contains(
				reasons, "historial SEC-006 ausente",
			) {
			t.Fatalf(
				"baseline sin historial: %+v",
				report,
			)
		}

	case "complete":
		if report.Verdict != adoptionReview ||
			len(report.Blockers) != 0 ||
			len(report.Pending) != 0 {
			t.Fatalf(
				"preflight completo: %+v",
				report,
			)
		}

	case "login":
		if report.Verdict != adoptionBlocked ||
			!facts.RoleInventory.Roles["poliredi_admin_executor"].CanLogin ||
			!strings.Contains(
				reasons, "LOGIN inesperado",
			) {
			t.Fatalf(
				"LOGIN indebido: %+v",
				report,
			)
		}

	case "extra":
		if report.Verdict != adoptionBlocked ||
			!strings.Contains(
				reasons, "membresia no autorizada",
			) {
			t.Fatalf(
				"membresia indebida: %+v",
				report,
			)
		}

	case "damaged":
		// Los roles ya fueron restaurados.
		// La estructura debe ser la causa
		// de este bloqueo.
		if issues := reviewSEC006RoleContract(
			facts.RoleInventory,
		); len(issues) != 0 {
			t.Fatalf(
				"roles no restaurados: %v",
				issues,
			)
		}

		if report.Verdict != adoptionBlocked ||
			!strings.Contains(
				reasons, "linea base",
			) {
			t.Fatalf(
				"estructura dañada: %+v",
				report,
			)
		}
	}

	t.Logf(
		"PASS: preflight integrado fase %s verdict=%s",
		phase, report.Verdict,
	)
}

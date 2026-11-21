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

func TestSEC006HistoryContractEphemeral(t *testing.T) {
	if os.Getenv("SEC006_H1_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	phase := os.Getenv("SEC006_H1_PHASE")

	reasons := map[string]string{
		"canonical":       "",
		"missing_check":   "requiere exactamente 4 restricciones",
		"missing_default": "columna applied_at incompatible",
		"extra_column":    "requiere exactamente 4 columnas",
		"modified_check":  "restriccion inesperada",
	}

	expectedReason, allowed := reasons[phase]
	if !allowed {
		t.Fatal("fase no autorizada")
	}

	database := "sec006_h1_" + phase + "_probe"

	raw := os.Getenv("SEC006_H1_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/"+database ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL no autorizada")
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
		marker != "SEC006_E3B3C7AB_H1_EPHEMERAL_ONLY" {
		t.Fatal("marcador efimero incorrecto")
	}

	facts, observeErr := observeAdoptionFacts(
		ctx, conn,
	)

	if phase == "canonical" {
		if observeErr != nil {
			t.Fatal(observeErr)
		}

		if !facts.HistoryTableFound ||
			len(facts.History) != 0 ||
			!facts.RoleInventory.Complete ||
			facts.BaselineVerified {
			t.Fatalf(
				"historial canonico inesperado: %+v",
				facts,
			)
		}

		plan, err := loadPlan(repositoryRoot())
		if err != nil {
			t.Fatal(err)
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("base sin baseline fue aceptada")
		}

		t.Log("PASS: historial canonico aceptado")
		return
	}

	if observeErr == nil {
		t.Fatalf(
			"historial alterado aceptado: %s",
			phase,
		)
	}

	if !strings.Contains(
		observeErr.Error(),
		"SEC006: contrato estructural del historial",
	) {
		t.Fatalf(
			"error no corresponde al contrato: %v",
			observeErr,
		)
	}

	if !strings.Contains(
		observeErr.Error(),
		expectedReason,
	) {
		t.Fatalf(
			"rechazo inesperado: %v",
			observeErr,
		)
	}

	t.Logf(
		"PASS: historial %s rechazado correctamente",
		phase,
	)
}

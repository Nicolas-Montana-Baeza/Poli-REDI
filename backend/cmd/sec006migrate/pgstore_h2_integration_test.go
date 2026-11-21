//go:build integration

package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006H2GuardsEphemeral(t *testing.T) {
	if os.Getenv("SEC006_H2_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	phase := os.Getenv("SEC006_H2_PHASE")
	switch phase {
	case "missing_check", "missing_default",
		"extra_column", "contended":
	default:
		t.Fatal("fase no autorizada")
	}

	database := "sec006_h2_" + phase + "_probe"
	raw := os.Getenv("SEC006_H2_URL")
	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/"+database ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
		t.Fatal("URL no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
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
			shobj_description(oid,'pg_database'), ''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7AB_H2_EPHEMERAL_ONLY" {
		t.Fatal("marcador de base incorrecto")
	}

	root := repositoryRoot()
	plan, err := loadPlan(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(plan) != 10 || plan[0].Number != 16 {
		t.Fatal("plan de migraciones inesperado")
	}

	data, err := os.ReadFile(filepath.Join(
		root,
		"database",
		"postgres",
		"migrations",
		plan[0].Filename,
	))
	if err != nil {
		t.Fatal(err)
	}

	var holder *pgx.Conn
	var heldTx pgx.Tx

	if phase == "contended" {
		holder, err = pgx.Connect(ctx, raw)
		if err != nil {
			t.Fatal(err)
		}
		defer holder.Close(context.Background())

		heldTx, err = holder.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer heldTx.Rollback(context.Background())

		_, err = heldTx.Exec(ctx, `
			LOCK TABLE public.sec006_schema_migrations
			IN ACCESS EXCLUSIVE MODE
		`)
		if err != nil {
			t.Fatal(err)
		}
	}

	result := withMigrationLock(
		ctx, conn,
		func(s *migrationSession) error {
			return s.applyNext(
				ctx, plan, plan[0], data,
			)
		},
	)

	if result == nil {
		t.Fatal("applyNext acepto estado inseguro")
	}

	if phase == "contended" {
		var pgErr *pgconn.PgError
		if !errors.As(result, &pgErr) ||
			pgErr.Code != "55P03" {
			t.Fatalf(
				"se esperaba lock_not_available: %v",
				result,
			)
		}

		// Liberar antes de consultar el historial.
		if err := heldTx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}

		t.Log("PASS: NOWAIT rechaza bloqueo concurrente")
	} else {
		if !strings.Contains(
			result.Error(),
			"SEC006: contrato estructural del historial",
		) {
			t.Fatalf(
				"rechazo no provino del contrato: %v",
				result,
			)
		}

		t.Logf(
			"PASS: contrato rechaza %s",
			phase,
		)
	}

	var count int
	err = conn.QueryRow(ctx, `
		SELECT count(*)
		FROM public.sec006_schema_migrations
	`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatalf(
			"historial alterado: count=%d err=%v",
			count, err,
		)
	}

	t.Log("PASS: cero migraciones registradas")
}

//go:build integration

package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006SnapshotStabilityEphemeral(t *testing.T) {
	if os.Getenv("SEC006_SNAPSHOT_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	raw := os.Getenv("SEC006_SNAPSHOT_TEST_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_snapshot_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	reader, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(context.Background())

	writer, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(context.Background())

	var marker string

	err = reader.QueryRow(ctx, `
		SELECT COALESCE(
			shobj_description(oid, 'pg_database'),
			''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7X_EPHEMERAL_ONLY" {
		t.Fatal("base efimera no verificada")
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	// Escritura exclusiva de preparacion, despues
	// de verificar la identidad de la base efimera.
	_, err = writer.Exec(ctx, `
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

	tx, err := reader.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())

	before, err := observeAdoptionFactsTx(ctx, tx)
	if err != nil {
		t.Fatal(err)
	}

	if !before.HistoryTableFound ||
		len(before.History) != 0 ||
		before.BaselineVerified {
		t.Fatalf("estado inicial inesperado: %+v", before)
	}

	// La segunda conexion confirma un INSERT mientras
	// la primera transaccion continua abierta.
	_, err = writer.Exec(ctx, `
		INSERT INTO public.sec006_schema_migrations
			(version, filename, sha256)
		VALUES ($1, $2, $3)
	`, plan[0].Number, plan[0].Filename, plan[0].SHA256)

	if err != nil {
		t.Fatal(err)
	}

	inside, err := observeAdoptionFactsTx(ctx, tx)
	if err != nil {
		t.Fatal(err)
	}

	if len(inside.History) != 0 {
		t.Fatal("snapshot cambio dentro de REPEATABLE READ")
	}

	t.Log("PASS: snapshot estable tras INSERT concurrente")

	outside, err := observeAdoptionFacts(ctx, writer)
	if err != nil {
		t.Fatal(err)
	}

	if len(outside.History) != 1 ||
		outside.History[0].SHA256 != plan[0].SHA256 {
		t.Fatalf(
			"nueva transaccion no observa el cambio: %+v",
			outside.History,
		)
	}

	t.Log("PASS: consulta nueva observa cambio confirmado")

	checkerPath := filepath.Join(
		repositoryRoot(),
		"docs",
		"mvp4",
		"sec006-sql-draft",
		"PG16_verify_sec006_baseline_structural.sql",
	)

	checker, err := os.ReadFile(checkerPath)
	if err != nil {
		t.Fatal(err)
	}

	body, err := extractPinnedBaselineDO(checker)
	if err != nil {
		t.Fatal(err)
	}

	// La base de prueba no posee el baseline 0001-0015.
	// El rechazo debe ocurrir dentro de la MISMA
	// transaccion en la que observamos el historial.
	valid, err := verifyBaselineStructuralTx(ctx, tx, body)
	if err != nil {
		t.Fatal(err)
	}

	if valid {
		t.Fatal("baseline inexistente fue aceptada")
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	t.Log("PASS: baseline invalida obliga rollback")

	// Verificar que READ ONLY impide DML incluso
	// cuando el cliente intenta escribir.
	readOnlyTx, err := reader.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer readOnlyTx.Rollback(context.Background())

	_, err = readOnlyTx.Exec(ctx, `
		INSERT INTO public.sec006_schema_migrations
			(version, filename, sha256)
		VALUES ($1, $2, $3)
	`, plan[1].Number, plan[1].Filename, plan[1].SHA256)

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) ||
		pgErr.Code != "25006" {
		t.Fatalf(
			"READ ONLY no rechazo correctamente INSERT: %v",
			err,
		)
	}

	if err := readOnlyTx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	t.Log("PASS: transaccion read-only rechaza INSERT")

	var count int
	err = writer.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM public.sec006_schema_migrations
	`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf(
			"historial alterado inesperadamente: %d",
			count,
		)
	}

	t.Log("PASS: historial final contiene solo una migracion")
}

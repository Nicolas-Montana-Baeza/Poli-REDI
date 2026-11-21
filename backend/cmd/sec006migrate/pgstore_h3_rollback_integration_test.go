//go:build integration

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006H3AtomicRollbackEphemeral(t *testing.T) {
	if os.Getenv("SEC006_H3_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	raw := os.Getenv("SEC006_H3_URL")
	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_h3_rollback_probe" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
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
			shobj_description(oid, 'pg_database'), ''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7AB_H3_EPHEMERAL_ONLY" {
		t.Fatal("base efimera no verificada")
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	if len(plan) != 10 || plan[0].Number != 16 {
		t.Fatal("plan inesperado")
	}

	// Se reemplazan SOLO los datos en memoria del
	// primer elemento del plan de esta prueba.
	// No se escribe ni altera ningun SQL oficial.
	prepareSynthetic := func(data []byte) migration {
		item := plan[0]
		item.SHA256 = fmt.Sprintf(
			"%x",
			sha256.Sum256(data),
		)
		// El SQL sintetico tambien cambia de tamaño.
		item.Bytes = int(len(data))
		plan[0] = item
		return item
	}

	// Esta migracion sintética crea un objeto y luego
	// provoca un error SQL deliberadamente.
	failingSQL := []byte(`BEGIN;
CREATE TABLE public.sec006_h3_partial (
    id integer PRIMARY KEY
);
DO $sec006_h3$
BEGIN
    RAISE EXCEPTION 'SEC006_H3_INTENTIONAL_FAILURE'
        USING ERRCODE = 'P0001';
END;
$sec006_h3$;
COMMIT;
`)

	failingItem := prepareSynthetic(failingSQL)

	err = withMigrationLock(
		ctx,
		conn,
		func(session *migrationSession) error {
			return session.applyNext(
				ctx,
				plan,
				failingItem,
				failingSQL,
			)
		},
	)

	var pgErr *pgconn.PgError

	if err == nil ||
		!errors.As(err, &pgErr) ||
		pgErr.Code != "P0001" ||
		!strings.Contains(
			err.Error(),
			"SEC006_H3_INTENTIONAL_FAILURE",
		) {
		t.Fatalf(
			"no se observo el fallo SQL previsto: %v",
			err,
		)
	}

	t.Log("PASS: fallo SQL intencional alcanzado")

	var objectExists bool

	err = conn.QueryRow(ctx, `
		SELECT to_regclass(
			'public.sec006_h3_partial'
		) IS NOT NULL
	`).Scan(&objectExists)

	if err != nil {
		t.Fatal(err)
	}

	if objectExists {
		t.Fatal("DDL parcial no fue revertido")
	}

	t.Log("PASS: DDL parcial revertido")

	var count int

	err = conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM public.sec006_schema_migrations
	`).Scan(&count)

	if err != nil || count != 0 {
		t.Fatalf(
			"historial alterado tras error: %d, %v",
			count,
			err,
		)
	}

	t.Log("PASS: historial sin registros parciales")

	// Un reintento exitoso permite comprobar que
	// no quedaron tablas ni bloqueos de la ejecucion
	// fallida.
	successSQL := []byte(`BEGIN;
CREATE TABLE public.sec006_h3_partial (
    id integer PRIMARY KEY
);
COMMIT;
`)

	successItem := prepareSynthetic(successSQL)

	err = withMigrationLock(
		ctx,
		conn,
		func(session *migrationSession) error {
			return session.applyNext(
				ctx,
				plan,
				successItem,
				successSQL,
			)
		},
	)

	if err != nil {
		t.Fatalf(
			"reintento controlado fallo: %v",
			err,
		)
	}

	err = conn.QueryRow(ctx, `
		SELECT to_regclass(
			'public.sec006_h3_partial'
		) IS NOT NULL
	`).Scan(&objectExists)

	if err != nil || !objectExists {
		t.Fatal("DDL exitoso no confirmado")
	}

	var version int
	var filename, checksum string

	err = conn.QueryRow(ctx, `
		SELECT version, filename, sha256
		FROM public.sec006_schema_migrations
	`).Scan(
		&version,
		&filename,
		&checksum,
	)

	if err != nil {
		t.Fatal(err)
	}

	if version != successItem.Number ||
		filename != successItem.Filename ||
		strings.TrimSpace(checksum) !=
			successItem.SHA256 {
		t.Fatal("historial confirmado inconsistente")
	}

	t.Log("PASS: reintento confirmado atomicamente")
	t.Log("PASS: bloqueo liberado despues del fallo")
}

//go:build integration

package adminexecutor

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestREP002ConcurrentRevocationRejected(t *testing.T) {
	if os.Getenv("POLIREDI_REP002_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	dsn := os.Getenv("REP002_RACE_DSN")
	nonce := os.Getenv("REP002_RACE_GUARD")

	u, err := url.Parse(dsn)
	if err != nil || u == nil || u.User == nil ||
		u.User.Username() != "postgres" ||
		net.ParseIP(u.Hostname()) == nil ||
		!net.ParseIP(u.Hostname()).IsLoopback() ||
		u.Path != "/poliredi" || nonce == "" {
		t.Fatal("conexion de prueba insegura")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 25*time.Second,
	)
	defer cancel()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(4)

	var guard string
	err = db.QueryRowContext(ctx,
		`SELECT nonce FROM public.rep002_ephemeral_test_guard`,
	).Scan(&guard)
	if err != nil || guard != nonce {
		t.Fatal("base no identificada como efimera")
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO public.users
			(id, email, full_name, is_admin, is_blocked)
		VALUES
			(94001, 'rep002-race-admin@example.invalid',
			 'Admin race', true, false),
			(94002, 'rep002-race-target@example.invalid',
			 'Target race', false, false)
	`)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(
		ctx, "SET LOCAL ROLE poliredi_admin_operator",
	); err != nil {
		t.Fatal(err)
	}

	// A fija su snapshot antes de la revocacion.
	var snapshot string
	if err := tx.QueryRowContext(
		ctx, "SELECT txid_current_snapshot()",
	).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}
	t.Log("A: snapshot fijado:", snapshot)

	// B revoca y confirma antes de la escritura de A.
	result, err := db.ExecContext(ctx, `
		UPDATE public.users
		SET is_blocked = true
		WHERE id = 94001
	`)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 1 {
		t.Fatal("B: revocacion no confirmada")
	}
	t.Log("B: bloqueo confirmado")

	// A intenta registrar usando su snapshot anterior.
	var raw []byte
	err = tx.QueryRowContext(ctx, `
		SELECT public.rep002_create_infraction_snapshot(
			94001,
			94002,
			NULL,
			'Prueba de revocacion concurrente'
		)
	`).Scan(&raw)

	if err == nil {
		err = tx.Commit()
	}

	if err == nil {
		t.Fatal("RIESGO: infraccion confirmada tras revocacion")
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) ||
		(pgErr.Code != "40001" && pgErr.Code != "42501") {
		t.Fatalf("fallo inesperado: %v", err)
	}

	_ = tx.Rollback()

	var count int
	err = db.QueryRowContext(ctx, `
		SELECT count(*)
		FROM public.user_infractions
		WHERE actor_user_id = 94001
	`).Scan(&count)
	if err != nil || count != 0 {
		t.Fatalf(
			"escritura indebida: count=%d err=%v",
			count, err,
		)
	}

	t.Log("PASS: revocacion impide registrar infraccion")
	t.Log("REP002: CONCURRENCIA CORREGIDA PASS")
}

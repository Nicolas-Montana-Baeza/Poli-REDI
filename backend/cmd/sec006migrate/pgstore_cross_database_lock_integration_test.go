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

func TestSEC006CrossDatabaseAdvisoryLockEphemeral(
	t *testing.T,
) {
	if os.Getenv("SEC006_CROSSDB_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	raw := os.Getenv("SEC006_CROSSDB_URL")
	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_lock_a" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
		t.Fatal("URL efimera no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	connect := func(database string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + database

		conn, err := pgx.Connect(ctx, target.String())
		if err != nil {
			t.Fatal(err)
		}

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
			marker != "SEC006_E3B3C7AC_EPHEMERAL_ONLY" {
			conn.Close(context.Background())
			t.Fatal("marcador efimero incorrecto")
		}

		return conn
	}

	holder := connect("sec006_lock_a")
	defer holder.Close(context.Background())

	competitorA := connect("sec006_lock_a")
	defer competitorA.Close(context.Background())

	competitorB := connect("sec006_lock_b")
	defer competitorB.Close(context.Background())

	tryLock := func(conn *pgx.Conn) bool {
		t.Helper()

		var acquired bool
		if err := conn.QueryRow(ctx, `
			SELECT pg_try_advisory_lock($1::bigint)
		`, sec006AdvisoryKey).Scan(&acquired); err != nil {
			t.Fatal(err)
		}

		return acquired
	}

	unlock := func(conn *pgx.Conn) {
		t.Helper()

		var released bool
		if err := conn.QueryRow(ctx, `
			SELECT pg_advisory_unlock($1::bigint)
		`, sec006AdvisoryKey).Scan(&released); err != nil {
			t.Fatal(err)
		}

		if !released {
			t.Fatal("bloqueo no liberado")
		}
	}

	if !tryLock(holder) {
		t.Fatal("no pudo obtener bloqueo inicial")
	}

	// En caso de fallo, cerrar la conexion
	// tambien libera su bloqueo de sesion.
	if tryLock(competitorA) {
		unlock(competitorA)
		t.Fatal("dos sesiones adquirieron misma clave en A")
	}

	t.Log("PASS: misma base impide doble adquisicion")

	// Ambos intentos usan la misma clave SEC-006.
	// El segundo ocurre en otra base del cluster.
	if !tryLock(competitorB) {
		t.Fatal(
			"se esperaba independencia entre bases",
		)
	}

	t.Log("PASS: otra base adquiere la misma clave")

	// Comprobar que pg_locks registra el OID
	// de la base donde se obtuvo cada bloqueo.
	for _, conn := range []*pgx.Conn{
		holder,
		competitorB,
	} {
		var count int

		err := conn.QueryRow(ctx, `
			SELECT count(*)
			FROM pg_catalog.pg_locks
			WHERE locktype = 'advisory'
			  AND pid = pg_backend_pid()
			  AND granted
			  AND database = (
				SELECT oid
				FROM pg_catalog.pg_database
				WHERE datname = current_database()
			  )
		`).Scan(&count)

		if err != nil || count != 1 {
			t.Fatalf(
				"registro pg_locks inesperado: %d, %v",
				count, err,
			)
		}
	}

	t.Log("PASS: pg_locks confirma ambito por base")

	unlock(competitorB)
	unlock(holder)

	if !tryLock(competitorA) {
		t.Fatal("bloqueo no disponible tras liberacion")
	}

	unlock(competitorA)

	t.Log("PASS: bloqueos liberados y reutilizables")
}

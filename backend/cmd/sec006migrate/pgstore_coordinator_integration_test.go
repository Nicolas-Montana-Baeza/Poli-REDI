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

func TestSEC006SharedCoordinatorEphemeral(t *testing.T) {
	if os.Getenv("SEC006_COORD_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	raw := os.Getenv("SEC006_COORD_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_coord_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	connect := func(database string) *pgx.Conn {
		t.Helper()

		u := *parsed
		u.Path = "/" + database

		conn, err := pgx.Connect(ctx, u.String())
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
			marker != "SEC006_E3B3C7AC_S2_EPHEMERAL_ONLY" {
			conn.Close(context.Background())
			t.Fatal("marcador efimero incorrecto")
		}

		return conn
	}

	// Dos actores compiten en la MISMA base
	// coordinadora, aunque trabajen sobre
	// bases de destino diferentes.
	coordinatorA := connect("sec006_coord_probe")
	defer coordinatorA.Close(context.Background())

	coordinatorB := connect("sec006_coord_probe")
	defer coordinatorB.Close(context.Background())

	targetA := connect("sec006_target_a")
	defer targetA.Close(context.Background())

	targetB := connect("sec006_target_b")
	defer targetB.Close(context.Background())

	tryLock := func(conn *pgx.Conn) (bool, error) {
		var acquired bool

		err := conn.QueryRow(ctx, `
			SELECT pg_try_advisory_lock($1::bigint)
		`, sec006AdvisoryKey).Scan(&acquired)

		return acquired, err
	}

	unlock := func(conn *pgx.Conn) {
		t.Helper()

		var released bool

		err := conn.QueryRow(ctx, `
			SELECT pg_advisory_unlock($1::bigint)
		`, sec006AdvisoryKey).Scan(&released)

		if err != nil || !released {
			t.Fatalf(
				"fallo al liberar bloqueo: %v",
				err,
			)
		}
	}

	acquired, err := tryLock(coordinatorA)
	if err != nil || !acquired {
		t.Fatalf(
			"primer bloqueo no adquirido: %v",
			err,
		)
	}

	t.Log("PASS: primer coordinador obtiene bloqueo")

	acquired, err = tryLock(coordinatorB)
	if err != nil {
		t.Fatal(err)
	}

	if acquired {
		unlock(coordinatorB)
		t.Fatal("segundo coordinador obtuvo bloqueo")
	}

	t.Log("PASS: segundo coordinador bloqueado")

	// Comprobar que los dos destinos existen
	// y son bases distintas.
	for _, item := range []struct {
		conn *pgx.Conn
		name string
	}{
		{targetA, "sec006_target_a"},
		{targetB, "sec006_target_b"},
	} {
		var name string

		err := item.conn.QueryRow(ctx, `
			SELECT current_database()
		`).Scan(&name)

		if err != nil || name != item.name {
			t.Fatalf(
				"destino inesperado: %s, %v",
				name, err,
			)
		}
	}

	t.Log("PASS: dos destinos comparten coordinador")

	// Inspeccionar el lock mantenido en
	// la base coordinadora.
	var heldLocks int

	err = coordinatorA.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_locks
		WHERE locktype = 'advisory'
		  AND granted
		  AND pid = pg_backend_pid()
		  AND database = (
			SELECT oid
			FROM pg_catalog.pg_database
			WHERE datname = current_database()
		  )
	`).Scan(&heldLocks)

	if err != nil || heldLocks != 1 {
		t.Fatalf(
			"bloqueo coordinador incorrecto: %d, %v",
			heldLocks, err,
		)
	}

	t.Log("PASS: bloqueo registrado en coordinador")

	// SIMULACION DE FALLA DE CONEXION
	// Exclusivamente en cluster efimero.
	//
	// Finalizar la sesion A debe liberar
	// su advisory lock.
	var holderPID int

	err = coordinatorA.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID)

	if err != nil {
		t.Fatal(err)
	}

	var terminated bool

	err = coordinatorB.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)

	if err != nil || !terminated {
		t.Fatalf(
			"terminacion efimera fallo: %v",
			err,
		)
	}

	// La liberacion puede no ser observable
	// instantaneamente: usar espera acotada.
	reacquired := false

	for attempt := 0; attempt < 40; attempt++ {
		acquired, err = tryLock(coordinatorB)
		if err != nil {
			t.Fatal(err)
		}

		if acquired {
			reacquired = true
			break
		}

		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}

	if !reacquired {
		t.Fatal(
			"lock no fue liberado tras perder sesion",
		)
	}

	t.Log("PASS: perdida de conexion libera bloqueo")

	// La finalizacion de coordinatorA NO
	// finaliza automaticamente las conexiones
	// de las bases de destino.
	for _, conn := range []*pgx.Conn{
		targetA, targetB,
	} {
		var alive int

		err := conn.QueryRow(ctx, `
			SELECT 1
		`).Scan(&alive)

		if err != nil || alive != 1 {
			t.Fatalf(
				"sesion destino inesperada: %v",
				err,
			)
		}
	}

	t.Log("PASS: destinos siguen vivos tras perder coordinador")

	unlock(coordinatorB)

	t.Log("PASS: segundo coordinador libera bloqueo")
}

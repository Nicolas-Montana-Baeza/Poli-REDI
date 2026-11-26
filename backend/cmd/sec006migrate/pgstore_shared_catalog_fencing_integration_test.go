//go:build integration

package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006S4SharedCatalogFencingEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S4_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	raw := os.Getenv("SEC006_S4_URL")
	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_s4_coord" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
		t.Fatal("URL efimera no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	connect := func(db string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + db

		conn, err := pgx.Connect(ctx, target.String())
		if err != nil {
			t.Fatal(err)
		}

		var marker string
		err = conn.QueryRow(ctx, `
			SELECT COALESCE(
				shobj_description(oid, 'pg_database'), ''
			)
			FROM pg_database
			WHERE datname = current_database()
		`).Scan(&marker)

		if err != nil ||
			marker != "SEC006_E3B3C7AC_S4_EPHEMERAL_ONLY" {
			conn.Close(context.Background())
			t.Fatal("base sin marcador efimero")
		}

		return conn
	}

	holder := connect("sec006_s4_coord")
	defer holder.Close(context.Background())

	controller := connect("sec006_s4_coord")
	defer controller.Close(context.Background())

	targetA := connect("sec006_s4_target_a")
	defer targetA.Close(context.Background())

	targetB := connect("sec006_s4_target_b")
	defer targetB.Close(context.Background())

	connections := []*pgx.Conn{
		holder, controller, targetA, targetB,
	}

	// Todas las conexiones deben pertenecer
	// al mismo cluster PostgreSQL.
	var clusterID string

	for _, conn := range connections {
		var id string
		err := conn.QueryRow(ctx, `
			SELECT system_identifier::text
			FROM pg_control_system()
		`).Scan(&id)

		if err != nil || id == "" {
			t.Fatalf("identidad de cluster: %v", err)
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("clusters distintos")
		}
	}

	t.Log("PASS: mismo cluster verificado")

	// pg_authid debe ser un catalogo compartido.
	for _, conn := range []*pgx.Conn{targetA, targetB} {
		var shared bool

		err := conn.QueryRow(ctx, `
			SELECT relisshared
			FROM pg_catalog.pg_class
			WHERE oid = 'pg_catalog.pg_authid'::regclass
		`).Scan(&shared)

		if err != nil || !shared {
			t.Fatalf(
				"pg_authid no es compartido: %v",
				err,
			)
		}
	}

	t.Log("PASS: catalogo compartido identificado")

	// Adquirir el advisory lock existente
	// en la base coordinadora.
	var acquired bool

	err = holder.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || !acquired {
		t.Fatal("coordinador inicial no adquirio lock")
	}

	var holderPID int

	err = holder.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID)

	if err != nil {
		t.Fatal(err)
	}

	// Abrir transaccion en la base destino A.
	txA, err := targetA.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(context.Background())

	// EXPERIMENTO SOLAMENTE:
	// bloqueo sobre catalogo del sistema.
	//
	// No trasladar esta sentencia a produccion
	// como consecuencia de un PASS.
	const sharedLockSQL = `
		LOCK TABLE pg_catalog.pg_authid
		IN SHARE ROW EXCLUSIVE MODE NOWAIT
	`

	_, err = txA.Exec(ctx, sharedLockSQL)
	if err != nil {
		t.Fatalf(
			"bloqueo experimental no disponible: %v",
			err,
		)
	}

	t.Log("PASS: destino A adquiere bloqueo transaccional")

	// La relacion compartida debe aparecer
	// en pg_locks con database = 0.
	var visible bool

	err = txA.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_catalog.pg_locks
			WHERE pid = pg_backend_pid()
			  AND locktype = 'relation'
			  AND database = 0
			  AND relation =
			      'pg_catalog.pg_authid'::regclass
			  AND mode = 'ShareRowExclusiveLock'
			  AND granted
		)
	`).Scan(&visible)

	if err != nil || !visible {
		t.Fatalf(
			"lock compartido no visible: %v",
			err,
		)
	}

	t.Log("PASS: pg_locks confirma database=0")

	// Cada intento usa una transaccion nueva;
	// una falla NOWAIT aborta esa transaccion.
	probeB := func(expectSuccess bool) {
		t.Helper()

		txB, err := targetB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}

		_, lockErr := txB.Exec(ctx, sharedLockSQL)

		rollbackErr := txB.Rollback(
			context.Background(),
		)
		if rollbackErr != nil {
			t.Fatalf(
				"rollback de prueba B: %v",
				rollbackErr,
			)
		}

		if expectSuccess {
			if lockErr != nil {
				t.Fatalf(
					"bloqueo deberia estar libre: %v",
					lockErr,
				)
			}
			return
		}

		var pgErr *pgconn.PgError

		if !errors.As(lockErr, &pgErr) ||
			pgErr.Code != "55P03" {
			t.Fatalf(
				"esperado NOWAIT 55P03, recibido: %v",
				lockErr,
			)
		}
	}

	// Primera comprobacion:
	// dos bases distintas compiten realmente.
	probeB(false)

	t.Log("PASS: destino B bloqueado entre bases")

	// Terminar solamente la conexion
	// coordinadora. La transaccion A permanece.
	var terminated bool

	err = controller.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)

	if err != nil || !terminated {
		t.Fatalf(
			"no se termino coordinador: %v",
			err,
		)
	}

	t.Log("PASS: conexion coordinadora perdida")

	// Otro coordinador ahora puede adquirir
	// el advisory lock liberado.
	reacquired := false

	for attempt := 0; attempt < 50; attempt++ {
		err = controller.QueryRow(ctx, `
			SELECT pg_try_advisory_lock($1::bigint)
		`, sec006AdvisoryKey).Scan(&reacquired)

		if err != nil {
			t.Fatal(err)
		}

		if reacquired {
			break
		}

		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}

	if !reacquired {
		t.Fatal("segundo coordinador no adquirio lock")
	}

	t.Log("PASS: nuevo coordinador obtiene advisory lock")

	// Confirmar que el destino original
	// sigue en su transaccion abierta.
	var alive int

	err = txA.QueryRow(ctx, `
		SELECT 1
	`).Scan(&alive)

	if err != nil || alive != 1 {
		t.Fatalf("transaccion A no sigue activa: %v", err)
	}

	// Aunque otro coordinador obtuvo el lock,
	// la base B sigue excluida de la seccion
	// transaccional compartida.
	probeB(false)

	t.Log("PASS: exclusion sobrevive perdida del coordinador")

	// Terminar la transaccion A.
	if err := txA.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	// Ahora B si debe conseguir el lock.
	probeB(true)

	t.Log("PASS: rollback libera bloqueo transaccional")

	var released bool

	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)

	if err != nil || !released {
		t.Fatal("segundo coordinador no libero lock")
	}

	t.Log("PASS: coordinador final liberado")
}

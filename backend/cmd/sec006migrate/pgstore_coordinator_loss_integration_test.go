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

func TestSEC006CoordinatorLossRollbackEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S3_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
	}

	raw := os.Getenv("SEC006_S3_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_s3_coord" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		40*time.Second,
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
				shobj_description(oid, 'pg_database'), ''
			)
			FROM pg_database
			WHERE datname = current_database()
		`).Scan(&marker)

		if err != nil ||
			marker != "SEC006_E3B3C7AC_S3_EPHEMERAL_ONLY" {
			conn.Close(context.Background())
			t.Fatal("base efimera no verificada")
		}

		return conn
	}

	holder := connect("sec006_s3_coord")
	defer holder.Close(context.Background())

	controller := connect("sec006_s3_coord")
	defer controller.Close(context.Background())

	target := connect("sec006_s3_target")
	defer target.Close(context.Background())

	observer := connect("sec006_s3_target")
	defer observer.Close(context.Background())

	// Confirmar identidad del MISMO cluster
	// mediante system_identifier.
	clusterID := ""

	for _, conn := range []*pgx.Conn{
		holder, controller, target, observer,
	} {
		var id string

		err := conn.QueryRow(ctx, `
			SELECT system_identifier::text
			FROM pg_catalog.pg_control_system()
		`).Scan(&id)

		if err != nil || id == "" {
			t.Fatalf("identidad del cluster: %v", err)
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("conexiones de clusters distintos")
		}
	}

	t.Log("PASS: identidad de cluster consistente")

	var holderPID, targetPID int

	if err := holder.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}

	if err := target.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&targetPID); err != nil {
		t.Fatal(err)
	}

	var acquired bool

	err = holder.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || !acquired {
		t.Fatal("no se obtuvo bloqueo coordinador")
	}

	err = controller.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || acquired {
		t.Fatal("exclusion mutua inicial invalida")
	}

	t.Log("PASS: coordinador posee bloqueo exclusivo")

	tx, err := target.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())

	// DDL deliberadamente sin confirmar.
	_, err = tx.Exec(ctx, `
		CREATE TABLE public.sec006_s3_partial (
			id integer PRIMARY KEY
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	workCtx, cancelWork := context.WithCancel(ctx)
	defer cancelWork()

	workResult := make(chan error, 1)

	go func() {
		_, workErr := tx.Exec(
			workCtx,
			`SELECT pg_sleep(20)`,
		)
		workResult <- workErr
	}()

	// No terminar el coordinador hasta que
	// el servidor confirme que el destino
	// esta ejecutando pg_sleep.
	active := false

	for attempt := 0; attempt < 80; attempt++ {
		err = observer.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_catalog.pg_stat_activity
				WHERE pid = $1
				  AND state = 'active'
				  AND query LIKE '%pg_sleep(20)%'
			)
		`, targetPID).Scan(&active)

		if err != nil {
			t.Fatal(err)
		}

		if active {
			break
		}

		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}

	if !active {
		t.Fatal("no se observo consulta activa")
	}

	t.Log("PASS: destino ejecuta SQL sin confirmar")

	// Monitor de prueba: propietario exclusivo
	// de la conexion holder desde este punto.
	//
	// Un error de heartbeat cancela el contexto
	// utilizado por la consulta de destino.
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	defer stopMonitor()

	lost := make(chan error, 1)

	go func() {
		ticker := time.NewTicker(
			50 * time.Millisecond,
		)
		defer ticker.Stop()

		for {
			select {
			case <-monitorCtx.Done():
				return
			case <-ticker.C:
				var alive int

				err := holder.QueryRow(
					monitorCtx,
					`SELECT 1`,
				).Scan(&alive)

				if err != nil || alive != 1 {
					cancelWork()
					lost <- err
					return
				}
			}
		}
	}()

	// Inyeccion de falla: terminar solamente
	// la conexion coordinadora efimera.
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

	t.Log("PASS: coordinador terminado deliberadamente")

	select {
	case monitorErr := <-lost:
		if monitorErr == nil {
			t.Fatal("perdida sin error del monitor")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("monitor no detecto perdida")
	}

	t.Log("PASS: monitor detecta perdida y cancela contexto")

	select {
	case workErr := <-workResult:
		if workErr == nil {
			t.Fatal("consulta termino sin cancelacion")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("consulta no fue interrumpida")
	}

	t.Log("PASS: SQL activo interrumpido")

	// Tras la cancelacion, pgx puede cerrar la
	// conexion. PostgreSQL revierte la transaccion
	// tanto por ROLLBACK como por desconexion.
	_ = tx.Rollback(context.Background())

	var exists bool

	err = observer.QueryRow(ctx, `
		SELECT to_regclass(
			'public.sec006_s3_partial'
		) IS NOT NULL
	`).Scan(&exists)

	if err != nil || exists {
		t.Fatalf(
			"DDL parcial persistio: %t, %v",
			exists, err,
		)
	}

	t.Log("PASS: DDL parcial revertido")

	// Otro coordinador ya puede adquirir la
	// misma clave. Esto demuestra por que la
	// deteccion tardia sigue siendo un riesgo.
	reacquired := false

	for attempt := 0; attempt < 40; attempt++ {
		err = controller.QueryRow(ctx, `
			SELECT pg_try_advisory_lock($1::bigint)
		`, sec006AdvisoryKey).Scan(&reacquired)

		if err != nil {
			t.Fatal(err)
		}

		if reacquired {
			break
		}

		time.Sleep(50 * time.Millisecond)
	}

	if !reacquired {
		t.Fatal("nuevo coordinador no obtuvo bloqueo")
	}

	var released bool

	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)

	if err != nil || !released {
		t.Fatal("nuevo coordinador no libero bloqueo")
	}

	t.Log("PASS: nuevo coordinador puede adquirir bloqueo")
}

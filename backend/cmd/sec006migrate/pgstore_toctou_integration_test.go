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

func TestSEC006S5TOCTOUStaleCommitEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S5_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero S5")
	}

	u, err := url.Parse(os.Getenv("SEC006_S5_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_s5_coord" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
		t.Fatal("URL efimera no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	const marker = "SEC006_E3B3C7AC_S5_EPHEMERAL_ONLY"
	var clusterID string

	connect := func(db string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + db

		conn, err := pgx.Connect(ctx, target.String())
		if err != nil {
			t.Fatal(err)
		}

		var actual, id string

		err = conn.QueryRow(ctx, `
			SELECT COALESCE(
				shobj_description(oid, 'pg_database'), ''
			)
			FROM pg_database
			WHERE datname = current_database()
		`).Scan(&actual)

		if err != nil || actual != marker {
			conn.Close(context.Background())
			t.Fatal("base sin marcador efimero")
		}

		err = conn.QueryRow(ctx, `
			SELECT system_identifier::text
			FROM pg_control_system()
		`).Scan(&id)

		if err != nil || id == "" {
			t.Fatalf("identidad de cluster: %v", err)
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("clusters diferentes")
		}

		return conn
	}

	holder := connect("sec006_s5_coord")
	defer holder.Close(context.Background())

	controller := connect("sec006_s5_coord")
	defer controller.Close(context.Background())

	targetA := connect("sec006_s5_target_a")
	defer targetA.Close(context.Background())

	writer := connect("sec006_s5_target_b")
	defer writer.Close(context.Background())

	promoterB := connect("sec006_s5_target_b")
	defer promoterB.Close(context.Background())

	observerB := connect("sec006_s5_target_b")
	defer observerB.Close(context.Background())

	var version string
	err = controller.QueryRow(ctx,
		`SHOW server_version_num`,
	).Scan(&version)

	if err != nil || !strings.HasPrefix(version, "16") {
		t.Fatalf("requiere PostgreSQL 16: %s %v", version, err)
	}

	t.Log("S5-E4 PASS: cluster efimero verificado")

	execSQL := func(conn *pgx.Conn, sql string) {
		t.Helper()

		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	execSQL(controller, `
		CREATE TABLE public.sec006_s5_e4_control (
			id integer PRIMARY KEY CHECK (id = 1),
			active_epoch bigint NOT NULL,
			phase text NOT NULL CHECK (
				phase IN ('active', 'preparing')
			)
		)
	`)

	execSQL(controller, `
		INSERT INTO public.sec006_s5_e4_control
		VALUES (1, 1, 'active')
	`)

	for _, conn := range []*pgx.Conn{targetA, writer} {
		execSQL(conn, `
			CREATE TABLE public.sec006_s5_e4_fence (
				id integer PRIMARY KEY CHECK (id = 1),
				epoch bigint NOT NULL CHECK (epoch > 0)
			)
		`)

		execSQL(conn, `
			INSERT INTO public.sec006_s5_e4_fence
			VALUES (1, 1)
		`)
	}

	execSQL(writer, `
		CREATE TABLE public.sec006_s5_e4_history (
			version integer PRIMARY KEY,
			writer_epoch bigint NOT NULL
		)
	`)

	var acquired bool
	err = holder.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || !acquired {
		t.Fatal("coordinador inicial no obtuvo lock")
	}

	var holderPID int
	err = holder.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID)

	if err != nil {
		t.Fatal(err)
	}

	// AUTORIZACION VULNERABLE:
	// comprobar el estado global y liberar
	// el bloqueo local antes de ejecutar DDL.
	var active int64
	var phase string

	err = holder.QueryRow(ctx, `
		SELECT active_epoch, phase
		FROM public.sec006_s5_e4_control
		WHERE id = 1
	`).Scan(&active, &phase)

	if err != nil || active != 1 || phase != "active" {
		t.Fatal("autorizacion global inicial invalida")
	}

	checkTx, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	var checkedEpoch int64
	err = checkTx.QueryRow(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e4_fence
		WHERE id = 1
		FOR UPDATE
	`).Scan(&checkedEpoch)

	if err != nil || checkedEpoch != 1 {
		t.Fatal("epoch local inicial invalido")
	}

	if err := checkTx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E4 PASS: autorizacion epoch 1 comprobada y liberada")

	// La transaccion antigua ya no conserva
	// el bloqueo de la fila de fencing.
	oldTx, err := writer.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer oldTx.Rollback(context.Background())

	_, err = oldTx.Exec(ctx, `
		CREATE TABLE public.sec006_s5_e4_ddl (
			id integer PRIMARY KEY
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E4 PASS: transaccion DDL antigua abierta")

	// El coordinador original pierde su conexion.
	var terminated bool
	err = controller.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)

	if err != nil || !terminated {
		t.Fatal("no se termino coordinador antiguo")
	}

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
		t.Fatal("sucesor no obtuvo coordinacion")
	}

	t.Log("S5-E4 PASS: sucesor recupera coordinacion")

	execSQL(controller, `
		UPDATE public.sec006_s5_e4_control
		SET phase = 'preparing'
		WHERE id = 1 AND active_epoch = 1
	`)

	// Las dos bases aceptan la promocion:
	// la transaccion vieja no retiene la fila.
	for _, conn := range []*pgx.Conn{targetA, promoterB} {
		command, err := conn.Exec(ctx, `
			UPDATE public.sec006_s5_e4_fence
			SET epoch = 2
			WHERE id = 1 AND epoch = 1
		`)
		if err != nil || command.RowsAffected() != 1 {
			t.Fatalf("promocion local invalida: %v", err)
		}
	}

	for _, conn := range []*pgx.Conn{targetA, promoterB} {
		var epoch int64

		err := conn.QueryRow(ctx, `
			SELECT epoch FROM public.sec006_s5_e4_fence
			WHERE id = 1
		`).Scan(&epoch)

		if err != nil || epoch != 2 {
			t.Fatal("destino no promovido a epoch 2")
		}
	}

	execSQL(controller, `
		UPDATE public.sec006_s5_e4_control
		SET active_epoch = 2, phase = 'active'
		WHERE id = 1
		  AND active_epoch = 1
		  AND phase = 'preparing'
	`)

	err = controller.QueryRow(ctx, `
		SELECT active_epoch, phase
		FROM public.sec006_s5_e4_control
		WHERE id = 1
	`).Scan(&active, &phase)

	if err != nil || active != 2 || phase != "active" {
		t.Fatal("takeover no se completo")
	}

	t.Log("S5-E4 PASS: epoch 2 activo en ambas bases")

	// El escritor antiguo usa la autorizacion
	// guardada antes del cambio de epoch.
	_, err = oldTx.Exec(ctx, `
		INSERT INTO public.sec006_s5_e4_history
		(version, writer_epoch) VALUES (1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}

	if err := oldTx.Commit(ctx); err != nil {
		t.Fatalf("COMMIT antiguo no reproducido: %v", err)
	}

	t.Log("S5-E4 PASS: COMMIT obsoleto posterior a takeover")

	var exists bool
	err = observerB.QueryRow(ctx, `
		SELECT to_regclass(
			'public.sec006_s5_e4_ddl'
		) IS NOT NULL
	`).Scan(&exists)

	if err != nil || !exists {
		t.Fatal("DDL obsoleto no persistio")
	}

	var count int
	err = observerB.QueryRow(ctx, `
		SELECT count(*)
		FROM public.sec006_s5_e4_history
		WHERE version = 1 AND writer_epoch = 1
	`).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("historial obsoleto no persistio")
	}

	t.Log("S5-E4 PASS: DDL e historial obsoletos persistidos")

	// Una comprobacion NUEVA rechazaria epoch 1,
	// pero no revierte el COMMIT ya realizado.
	guardTx, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	var currentEpoch int64
	err = guardTx.QueryRow(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e4_fence
		WHERE id = 1
		FOR UPDATE
	`).Scan(&currentEpoch)

	if err != nil {
		t.Fatal(err)
	}

	if err := guardTx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	if currentEpoch != 2 || currentEpoch == checkedEpoch {
		t.Fatal("la generacion no cambio")
	}

	t.Log("S5-E4 PASS: comprobacion nueva detecta epoch obsoleto")

	var released bool
	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)

	if err != nil || !released {
		t.Fatal("sucesor no libero advisory lock")
	}

	t.Log("S5-E4: carrera TOCTOU reproducida")
}

//go:build integration

package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006S5TOCTOUBarrierEphemeral(t *testing.T) {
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

		targetURL := *u
		targetURL.Path = "/" + db

		conn, err := pgx.Connect(ctx, targetURL.String())
		if err != nil {
			t.Fatal(err)
		}

		var actual, id, version string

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

		err = conn.QueryRow(ctx, `
			SHOW server_version_num
		`).Scan(&version)
		if err != nil || !strings.HasPrefix(version, "16") {
			t.Fatalf("requiere PostgreSQL 16: %v", err)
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

	oldA := connect("sec006_s5_target_a")
	defer oldA.Close(context.Background())

	promoterA := connect("sec006_s5_target_a")
	defer promoterA.Close(context.Background())

	promoterB := connect("sec006_s5_target_b")
	defer promoterB.Close(context.Background())

	t.Log("S5-E5 PASS: cluster efimero verificado")

	execSQL := func(conn *pgx.Conn, sql string) {
		t.Helper()
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	execSQL(controller, `
		CREATE TABLE public.sec006_s5_e5_control (
			id integer PRIMARY KEY CHECK (id = 1),
			active_epoch bigint NOT NULL,
			next_epoch bigint NOT NULL,
			phase text NOT NULL CHECK (
				phase IN ('active', 'preparing')
			)
		)
	`)

	execSQL(controller, `
		INSERT INTO public.sec006_s5_e5_control
		VALUES (1, 1, 1, 'active')
	`)

	for _, conn := range []*pgx.Conn{promoterA, promoterB} {
		execSQL(conn, `
			CREATE TABLE public.sec006_s5_e5_fence (
				id integer PRIMARY KEY CHECK (id = 1),
				epoch bigint NOT NULL CHECK (epoch > 0)
			)
		`)

		execSQL(conn, `
			INSERT INTO public.sec006_s5_e5_fence
			VALUES (1, 1)
		`)

		execSQL(conn, `
			CREATE TABLE public.sec006_s5_e5_history (
				version integer PRIMARY KEY,
				writer_epoch bigint NOT NULL
			)
		`)
	}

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

	// CORRECCION RESPECTO A E4:
	// La autorizacion y el DDL comparten
	// transaccion y bloqueo de fila.
	oldTx, err := oldA.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer oldTx.Rollback(context.Background())

	var current int64
	err = oldTx.QueryRow(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e5_fence
		WHERE id = 1
		FOR UPDATE
	`).Scan(&current)
	if err != nil || current != 1 {
		t.Fatal("epoch inicial incorrecto")
	}

	_, err = oldTx.Exec(ctx, `
		CREATE TABLE public.sec006_s5_e5_old_ddl (
			id integer PRIMARY KEY
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = oldTx.Exec(ctx, `
		INSERT INTO public.sec006_s5_e5_history
		(version, writer_epoch) VALUES (1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E5 PASS: DDL e historial protegidos por FOR UPDATE")

	// El coordinador se desconecta, pero
	// el bloqueo de la TX destino permanece.
	var terminated bool
	err = controller.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)
	if err != nil || !terminated {
		t.Fatal("coordinador original no terminado")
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
		t.Fatal("sucesor no adquirio coordinacion")
	}

	execSQL(controller, `
		UPDATE public.sec006_s5_e5_control
		SET next_epoch = 2, phase = 'preparing'
		WHERE id = 1 AND active_epoch = 1
		  AND next_epoch = 1 AND phase = 'active'
	`)

	t.Log("S5-E5 PASS: coordinador recuperado y preparing registrado")

	// B puede promocionarse primero, pero
	// esto no completa el takeover global.
	execSQL(promoterB, `
		UPDATE public.sec006_s5_e5_fence
		SET epoch = 2
		WHERE id = 1 AND epoch = 1
	`)

	// A NO puede promocionarse: oldTx mantiene
	// FOR UPDATE hasta COMMIT o ROLLBACK.
	waitTx, err := promoterA.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = waitTx.Exec(ctx, `
		SET LOCAL lock_timeout = '250ms'
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, lockErr := waitTx.Exec(ctx, `
		UPDATE public.sec006_s5_e5_fence
		SET epoch = 2
		WHERE id = 1 AND epoch = 1
	`)
	_ = waitTx.Rollback(context.Background())

	var pgErr *pgconn.PgError
	if !errors.As(lockErr, &pgErr) ||
		pgErr.Code != "55P03" {
		t.Fatalf("esperado bloqueo 55P03: %v", lockErr)
	}

	t.Log("S5-E5 PASS: takeover bloqueado por transaccion antigua")

	var active, next int64
	var phase string

	readControl := func() {
		t.Helper()
		err := controller.QueryRow(ctx, `
			SELECT active_epoch, next_epoch, phase
			FROM public.sec006_s5_e5_control
			WHERE id = 1
		`).Scan(&active, &next, &phase)
		if err != nil {
			t.Fatal(err)
		}
	}

	readControl()
	if active != 1 || next != 2 || phase != "preparing" {
		t.Fatal("transferencia activada prematuramente")
	}

	t.Log("S5-E5 PASS: epoch global no activado durante bloqueo")

	// El escritor antiguo confirma ANTES
	// de completar la transferencia global.
	if err := oldTx.Commit(ctx); err != nil {
		t.Fatalf("COMMIT antiguo antes de takeover: %v", err)
	}

	t.Log("S5-E5 PASS: escritor antiguo termina antes de takeover")

	execSQL(promoterA, `
		UPDATE public.sec006_s5_e5_fence
		SET epoch = 2
		WHERE id = 1 AND epoch = 1
	`)

	for _, conn := range []*pgx.Conn{promoterA, promoterB} {
		var epoch int64
		err := conn.QueryRow(ctx, `
			SELECT epoch FROM public.sec006_s5_e5_fence
			WHERE id = 1
		`).Scan(&epoch)
		if err != nil || epoch != 2 {
			t.Fatal("promocion incompleta")
		}
	}

	readControl()
	if active != 1 || next != 2 || phase != "preparing" {
		t.Fatal("estado previo a activacion incorrecto")
	}

	command, err := controller.Exec(ctx, `
		UPDATE public.sec006_s5_e5_control
		SET active_epoch = 2, phase = 'active'
		WHERE id = 1 AND active_epoch = 1
		  AND next_epoch = 2 AND phase = 'preparing'
	`)
	if err != nil || command.RowsAffected() != 1 {
		t.Fatal("activacion global no confirmada")
	}

	readControl()
	if active != 2 || next != 2 || phase != "active" {
		t.Fatal("epoch global inconsistente")
	}

	t.Log("S5-E5 PASS: takeover completo tras terminar escritor")

	errStale := errors.New("epoch obsoleto")

	// Todo escritor cooperativo debe mantener
	// el bloqueo hasta el COMMIT.
	write := func(conn *pgx.Conn, claimed int64) error {
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,
		})
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())

		var epoch int64
		err = tx.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e5_fence
			WHERE id = 1
			FOR UPDATE
		`).Scan(&epoch)
		if err != nil {
			return err
		}
		if epoch != claimed {
			return errStale
		}

		_, err = tx.Exec(ctx, `
			CREATE TABLE public.sec006_s5_e5_new_ddl (
				id integer PRIMARY KEY
			)
		`)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.sec006_s5_e5_history
			(version, writer_epoch) VALUES (2, 2)
		`)
		if err != nil {
			return err
		}

		return tx.Commit(ctx)
	}

	for _, conn := range []*pgx.Conn{promoterA, promoterB} {
		if err := write(conn, 1); !errors.Is(err, errStale) {
			t.Fatalf("escritor antiguo no rechazado: %v", err)
		}
	}

	t.Log("S5-E5 PASS: escritores obsoletos rechazados")

	for _, conn := range []*pgx.Conn{promoterA, promoterB} {
		if err := write(conn, 2); err != nil {
			t.Fatal(err)
		}

		var exists bool
		err := conn.QueryRow(ctx, `
			SELECT to_regclass(
				'public.sec006_s5_e5_new_ddl'
			) IS NOT NULL
		`).Scan(&exists)
		if err != nil || !exists {
			t.Fatal("DDL de epoch 2 ausente")
		}

		var count int
		err = conn.QueryRow(ctx, `
			SELECT count(*)
			FROM public.sec006_s5_e5_history
			WHERE version = 2 AND writer_epoch = 2
		`).Scan(&count)
		if err != nil || count != 1 {
			t.Fatal("historial de epoch 2 ausente")
		}
	}

	t.Log("S5-E5 PASS: DDL e historial autorizados confirmados")

	var released bool
	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)
	if err != nil || !released {
		t.Fatal("sucesor no libero advisory lock")
	}

	t.Log("S5-E5 PASS: coordinador liberado")
}

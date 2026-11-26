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

func TestSEC006S5EpochBarrierEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S5_EPHEMERAL") != "1" {
		t.Skip("requiere cluster S5 efimero")
	}

	u, err := url.Parse(os.Getenv("SEC006_S5_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_s5_coord" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" {
		t.Fatal("URL S5 no autorizada")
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

		var actual string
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

		var id string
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

	oldA := connect("sec006_s5_target_a")
	defer oldA.Close(context.Background())

	barrierA := connect("sec006_s5_target_a")
	defer barrierA.Close(context.Background())

	barrierB := connect("sec006_s5_target_b")
	defer barrierB.Close(context.Background())

	snapshotB := connect("sec006_s5_target_b")
	defer snapshotB.Close(context.Background())

	t.Log("S5-E2 PASS: cluster y marcadores verificados")

	// Tablas exclusivas del laboratorio, creadas en
	// dos bases del mismo cluster desechable.
	for _, conn := range []*pgx.Conn{oldA, barrierB} {
		for _, sql := range []string{
			`CREATE TABLE public.sec006_s5_e2_fence (
				id integer PRIMARY KEY CHECK (id = 1),
				epoch bigint NOT NULL CHECK (epoch > 0)
			)`,
			`INSERT INTO public.sec006_s5_e2_fence
				(id, epoch) VALUES (1, 1)`,
			`CREATE TABLE public.sec006_s5_e2_history (
				version integer PRIMARY KEY,
				writer_epoch bigint NOT NULL
			)`,
		} {
			if _, err := conn.Exec(ctx, sql); err != nil {
				t.Fatal(err)
			}
		}
	}

	var acquired bool
	err = holder.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)
	if err != nil || !acquired {
		t.Fatal("coordinador inicial no obtuvo lock")
	}

	var holderPID int
	if err := holder.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}

	// A adquiere el bloqueo de epoch dentro
	// de la misma transaccion que ejecuta DDL.
	txA, err := oldA.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(context.Background())

	var epoch int64
	err = txA.QueryRow(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e2_fence
		WHERE id = 1
		FOR UPDATE
	`).Scan(&epoch)
	if err != nil || epoch != 1 {
		t.Fatalf("epoch inicial invalido: %d, %v", epoch, err)
	}

	_, err = txA.Exec(ctx, `
		CREATE TABLE public.sec006_s5_e2_early_ddl
		(id integer PRIMARY KEY)
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = txA.Exec(ctx, `
		INSERT INTO public.sec006_s5_e2_history
		(version, writer_epoch) VALUES (1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E2 PASS: transaccion antigua mantiene barrera")

	// Se pierde el coordinador, pero no la TX destino.
	var terminated bool
	err = controller.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)
	if err != nil || !terminated {
		t.Fatal("no se termino coordinador")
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
		t.Fatal("nuevo coordinador no adquirio lock")
	}

	t.Log("S5-E2 PASS: nuevo coordinador obtiene advisory lock")

	// La nueva coordinacion NO puede instalar epoch=2
	// mientras la transaccion antigua retiene FOR UPDATE.
	waitTx, err := barrierA.Begin(ctx)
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
		UPDATE public.sec006_s5_e2_fence
		SET epoch = 2
		WHERE id = 1 AND epoch = 1
	`)
	_ = waitTx.Rollback(context.Background())

	var pgErr *pgconn.PgError
	if !errors.As(lockErr, &pgErr) ||
		pgErr.Code != "55P03" {
		t.Fatalf("esperado lock timeout 55P03: %v", lockErr)
	}

	t.Log("S5-E2 PASS: transferencia bloqueada por TX antigua")

	// Crear un snapshot antiguo en B para probar
	// el rechazo por concurrencia tras el takeover.
	staleTx, err := snapshotB.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer staleTx.Rollback(context.Background())

	var seen int64
	err = staleTx.QueryRow(ctx, `
		SELECT epoch FROM public.sec006_s5_e2_fence
		WHERE id = 1
	`).Scan(&seen)
	if err != nil || seen != 1 {
		t.Fatal("snapshot inicial invalido")
	}

	// La TX antigua puede confirmar ANTES de completar
	// el takeover. No se afirma fencing desde la
	// simple adquisicion del advisory lock.
	if err := txA.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E2 PASS: TX antigua termina antes de takeover")

	promote := func(conn *pgx.Conn) {
		t.Helper()

		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())

		result, err := tx.Exec(ctx, `
			UPDATE public.sec006_s5_e2_fence
			SET epoch = 2
			WHERE id = 1 AND epoch = 1
		`)
		if err != nil || result.RowsAffected() != 1 {
			t.Fatalf("promocion invalida: %v", err)
		}

		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}

	// El takeover global solo se considera completo
	// DESPUES de verificar ambas bases.
	promote(barrierA)
	promote(barrierB)

	for _, conn := range []*pgx.Conn{barrierA, barrierB} {
		var current int64
		err := conn.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e2_fence
			WHERE id = 1
		`).Scan(&current)
		if err != nil || current != 2 {
			t.Fatal("takeover incompleto")
		}
	}

	t.Log("S5-E2 PASS: epoch 2 instalado en ambas bases")

	// Snapshot REPEATABLE READ iniciado antes
	// del takeover: FOR UPDATE debe rechazarlo.
	_, staleErr := staleTx.Exec(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e2_fence
		WHERE id = 1
		FOR UPDATE
	`)
	if !errors.As(staleErr, &pgErr) ||
		pgErr.Code != "40001" {
		t.Fatalf("esperado SQLSTATE 40001: %v", staleErr)
	}
	_ = staleTx.Rollback(context.Background())

	t.Log("S5-E2 PASS: snapshot antiguo rechazado con 40001")

	errStale := errors.New("epoch obsoleto")

	guardedWrite := func(
		conn *pgx.Conn,
		claimedEpoch int64,
	) error {
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,
		})
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())

		var current int64
		err = tx.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e2_fence
			WHERE id = 1
			FOR UPDATE
		`).Scan(&current)
		if err != nil {
			return err
		}
		if current != claimedEpoch {
			return errStale
		}

		// DDL e historial dentro de la misma TX
		// que conserva el bloqueo de fencing.
		_, err = tx.Exec(ctx, `
			CREATE TABLE public.sec006_s5_e2_late_ddl
			(id integer PRIMARY KEY)
		`)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.sec006_s5_e2_history
			(version, writer_epoch) VALUES (2, 2)
		`)
		if err != nil {
			return err
		}

		return tx.Commit(ctx)
	}

	for _, conn := range []*pgx.Conn{barrierA, barrierB} {
		if err := guardedWrite(conn, 1); !errors.Is(err, errStale) {
			t.Fatalf("escritor obsoleto no rechazado: %v", err)
		}
	}

	t.Log("S5-E2 PASS: escritores de epoch 1 rechazados")

	for _, conn := range []*pgx.Conn{barrierA, barrierB} {
		if err := guardedWrite(conn, 2); err != nil {
			t.Fatal(err)
		}

		var exists bool
		err := conn.QueryRow(ctx, `
			SELECT to_regclass(
				'public.sec006_s5_e2_late_ddl'
			) IS NOT NULL
		`).Scan(&exists)
		if err != nil || !exists {
			t.Fatal("DDL de nueva generacion ausente")
		}

		var count int
		err = conn.QueryRow(ctx, `
			SELECT count(*)
			FROM public.sec006_s5_e2_history
			WHERE version = 2 AND writer_epoch = 2
		`).Scan(&count)
		if err != nil || count != 1 {
			t.Fatal("historial de nueva generacion invalido")
		}
	}

	t.Log("S5-E2 PASS: DDL e historial epoch 2 confirmados")

	var released bool
	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)
	if err != nil || !released {
		t.Fatal("coordinador no libero advisory lock")
	}

	t.Log("S5-E2 PASS: coordinador liberado")
}

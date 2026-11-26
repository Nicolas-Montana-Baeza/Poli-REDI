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

func TestSEC006S5PartialTakeoverRecoveryEphemeral(t *testing.T) {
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

		var actual, systemID string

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
		`).Scan(&systemID)

		if err != nil || systemID == "" {
			t.Fatalf("identidad de cluster: %v", err)
		}

		if clusterID == "" {
			clusterID = systemID
		} else if clusterID != systemID {
			t.Fatal("clusters diferentes")
		}

		return conn
	}

	coordinator := connect("sec006_s5_coord")
	defer coordinator.Close(context.Background())

	recovery := connect("sec006_s5_coord")
	defer recovery.Close(context.Background())

	targetA := connect("sec006_s5_target_a")
	defer targetA.Close(context.Background())

	targetB := connect("sec006_s5_target_b")
	defer targetB.Close(context.Background())

	t.Log("S5-E3 PASS: cluster efimero verificado")

	execSQL := func(conn *pgx.Conn, sql string) {
		t.Helper()
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	execSQL(coordinator, `
		CREATE TABLE public.sec006_s5_e3_control (
			id integer PRIMARY KEY CHECK (id = 1),
			active_epoch bigint NOT NULL,
			next_epoch bigint NOT NULL,
			phase text NOT NULL CHECK (
				phase IN ('active', 'preparing')
			),
			CHECK (next_epoch >= active_epoch)
		)
	`)

	execSQL(coordinator, `
		INSERT INTO public.sec006_s5_e3_control
		VALUES (1, 1, 1, 'active')
	`)

	for _, conn := range []*pgx.Conn{targetA, targetB} {
		execSQL(conn, `
			CREATE TABLE public.sec006_s5_e3_fence (
				id integer PRIMARY KEY CHECK (id = 1),
				epoch bigint NOT NULL CHECK (epoch > 0)
			)
		`)

		execSQL(conn, `
			INSERT INTO public.sec006_s5_e3_fence
			VALUES (1, 1)
		`)
	}

	readEpoch := func(conn *pgx.Conn) int64 {
		t.Helper()

		var epoch int64
		if err := conn.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e3_fence
			WHERE id = 1
		`).Scan(&epoch); err != nil {
			t.Fatal(err)
		}

		return epoch
	}

	readControl := func() (int64, int64, string) {
		t.Helper()

		var active, next int64
		var phase string

		err := recovery.QueryRow(ctx, `
			SELECT active_epoch, next_epoch, phase
			FROM public.sec006_s5_e3_control
			WHERE id = 1
		`).Scan(&active, &next, &phase)

		if err != nil {
			t.Fatal(err)
		}

		return active, next, phase
	}

	// La promocion es idempotente por destino.
	// Conserva el bloqueo de la fila hasta COMMIT.
	promote := func(conn *pgx.Conn) {
		t.Helper()

		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())

		var epoch int64
		err = tx.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e3_fence
			WHERE id = 1
			FOR UPDATE
		`).Scan(&epoch)

		if err != nil {
			t.Fatal(err)
		}

		switch epoch {
		case 1:
			_, err = tx.Exec(ctx, `
				UPDATE public.sec006_s5_e3_fence
				SET epoch = 2
				WHERE id = 1 AND epoch = 1
			`)
			if err != nil {
				t.Fatal(err)
			}
		case 2:
			// Reintento: destino ya actualizado.
		default:
			t.Fatalf("epoch inesperado: %d", epoch)
		}

		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}

	// Compuerta COOPERATIVA, exclusivamente de
	// laboratorio. No constituye fencing atomico.
	authorized := func(conn *pgx.Conn, claimed int64) bool {
		t.Helper()

		active, next, phase := readControl()
		if phase != "active" ||
			active != claimed ||
			next != claimed {
			return false
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())

		var localEpoch int64
		err = tx.QueryRow(ctx, `
			SELECT epoch
			FROM public.sec006_s5_e3_fence
			WHERE id = 1
			FOR UPDATE
		`).Scan(&localEpoch)

		if err != nil {
			t.Fatal(err)
		}

		return localEpoch == claimed
	}

	if !authorized(targetA, 1) ||
		!authorized(targetB, 1) {
		t.Fatal("estado inicial no autorizado")
	}

	// Registrar intencion antes de promocionar
	// ninguna base. No activar epoch 2 todavia.
	command, err := coordinator.Exec(ctx, `
		UPDATE public.sec006_s5_e3_control
		SET next_epoch = 2, phase = 'preparing'
		WHERE id = 1
		  AND active_epoch = 1
		  AND next_epoch = 1
		  AND phase = 'active'
	`)

	if err != nil || command.RowsAffected() != 1 {
		t.Fatalf("preparacion invalida: %v", err)
	}

	t.Log("S5-E3 PASS: transferencia marcada preparing")

	// Promocion parcial: A=2, B=1.
	promote(targetA)

	if readEpoch(targetA) != 2 ||
		readEpoch(targetB) != 1 {
		t.Fatal("no se reprodujo promocion parcial")
	}

	t.Log("S5-E3 PASS: promocion parcial A=2 B=1")

	// Inyectar perdida real de la conexion que
	// inicio la transferencia.
	var coordinatorPID int

	err = coordinator.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&coordinatorPID)

	if err != nil {
		t.Fatal(err)
	}

	var terminated bool

	err = recovery.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, coordinatorPID).Scan(&terminated)

	if err != nil || !terminated {
		t.Fatal("fallo al terminar coordinador")
	}

	t.Log("S5-E3 PASS: coordinador perdido tras promocion parcial")

	active, next, phase := readControl()

	if active != 1 || next != 2 || phase != "preparing" {
		t.Fatal("estado parcial erroneamente activado")
	}

	if authorized(targetA, 2) ||
		authorized(targetB, 2) ||
		authorized(targetA, 1) ||
		authorized(targetB, 1) {
		t.Fatal("compuerta cooperativa autorizo estado parcial")
	}

	t.Log("S5-E3 PASS: estado parcial sin autorizacion global")

	// LIMITACION: una sesion que omite la
	// compuerta global aun puede bloquear la
	// fila local de B con epoch antiguo.
	txB, err := targetB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	var localB int64
	err = txB.QueryRow(ctx, `
		SELECT epoch
		FROM public.sec006_s5_e3_fence
		WHERE id = 1
		FOR UPDATE
	`).Scan(&localB)

	if err != nil || localB != 1 {
		t.Fatal("comprobacion local de B inesperada")
	}

	if err := txB.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	t.Log("S5-E3 LIMITACION: B conserva epoch 1 local durante preparing")

	// Recuperacion: repetir A sin alterarlo,
	// completar B y verificar ambos destinos.
	promote(targetA)
	promote(targetB)

	// Segundo intento: demostrar idempotencia.
	promote(targetA)
	promote(targetB)

	if readEpoch(targetA) != 2 ||
		readEpoch(targetB) != 2 {
		t.Fatal("recuperacion incompleta")
	}

	active, next, phase = readControl()

	if active != 1 || next != 2 || phase != "preparing" {
		t.Fatal("se activo epoch sin autorizacion")
	}

	t.Log("S5-E3 PASS: recuperacion idempotente A=2 B=2")

	// Activacion posterior a la comprobacion
	// de ambas bases: laboratorio cooperativo.
	command, err = recovery.Exec(ctx, `
		UPDATE public.sec006_s5_e3_control
		SET active_epoch = 2, phase = 'active'
		WHERE id = 1
		  AND active_epoch = 1
		  AND next_epoch = 2
		  AND phase = 'preparing'
	`)

	if err != nil || command.RowsAffected() != 1 {
		t.Fatalf("activacion invalida: %v", err)
	}

	active, next, phase = readControl()

	if active != 2 || next != 2 || phase != "active" {
		t.Fatal("activacion final inconsistente")
	}

	t.Log("S5-E3 PASS: epoch 2 activado tras verificacion")

	if authorized(targetA, 1) ||
		authorized(targetB, 1) {
		t.Fatal("compuerta autoriza epoch antiguo")
	}

	if !authorized(targetA, 2) ||
		!authorized(targetB, 2) {
		t.Fatal("compuerta rechaza epoch vigente")
	}

	t.Log("S5-E3 PASS: autorizacion cooperativa valida epoch 2")
}

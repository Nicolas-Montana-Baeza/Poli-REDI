//go:build integration

package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006S5StaleCoordinatorCommitEphemeral(t *testing.T) {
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

	connect := func(db string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + db

		conn, err := pgx.Connect(ctx, target.String())
		if err != nil {
			t.Fatalf("conexion %s: %v", db, err)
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
			t.Fatal("base S5 sin marcador efimero")
		}

		return conn
	}

	holder := connect("sec006_s5_coord")
	defer holder.Close(context.Background())

	controller := connect("sec006_s5_coord")
	defer controller.Close(context.Background())

	target := connect("sec006_s5_target_a")
	defer target.Close(context.Background())

	observer := connect("sec006_s5_target_a")
	defer observer.Close(context.Background())

	var clusterID string

	for _, conn := range []*pgx.Conn{
		holder, controller, target, observer,
	} {
		var id string
		if err := conn.QueryRow(ctx, `
			SELECT system_identifier::text
			FROM pg_control_system()
		`).Scan(&id); err != nil || id == "" {
			t.Fatalf("identidad de cluster: %v", err)
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("conexiones en clusters distintos")
		}
	}

	var version string
	if err := target.QueryRow(
		ctx, `SHOW server_version_num`,
	).Scan(&version); err != nil ||
		!strings.HasPrefix(version, "16") {
		t.Fatalf("PostgreSQL 16 requerido: %s, %v",
			version, err)
	}

	t.Log("S5-E1 PASS: cluster y marcadores verificados")

	var acquired bool
	err = holder.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || !acquired {
		t.Fatal("coordinador A no obtuvo advisory lock")
	}

	var holderPID int
	if err := holder.QueryRow(ctx, `
		SELECT pg_backend_pid()
	`).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}

	tx, err := target.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())

	// Esquema e historial SIMULADOS.
	// No se utilizan tablas reales del migrador.
	for _, sql := range []string{
		`CREATE TABLE public.sec006_s5_probe_schema
			(id integer PRIMARY KEY)`,
		`CREATE TABLE public.sec006_s5_probe_history
			(version integer PRIMARY KEY)`,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	t.Log("S5-E1 PASS: DDL abierto antes de perder coordinador")

	var terminated bool
	err = controller.QueryRow(ctx, `
		SELECT pg_terminate_backend($1)
	`, holderPID).Scan(&terminated)

	if err != nil || !terminated {
		t.Fatal("no pudo terminar coordinador A")
	}

	t.Log("S5-E1 PASS: coordinador terminado")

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

	t.Log("S5-E1 PASS: sucesor obtiene advisory lock")

	// La conexion de destino nunca perdio su transaccion.
	// No existe una barrera global que invalide este COMMIT.
	for _, sql := range []string{
		`INSERT INTO public.sec006_s5_probe_schema VALUES (1)`,
		`INSERT INTO public.sec006_s5_probe_history VALUES (25)`,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("COMMIT obsoleto rechazado: %v", err)
	}

	t.Log("S5-E1 PASS: transaccion antigua hace COMMIT")

	var schemaRows, historyRows int

	err = observer.QueryRow(ctx, `
		SELECT count(*)
		FROM public.sec006_s5_probe_schema
	`).Scan(&schemaRows)
	if err != nil {
		t.Fatal(err)
	}

	err = observer.QueryRow(ctx, `
		SELECT count(*)
		FROM public.sec006_s5_probe_history
	`).Scan(&historyRows)
	if err != nil {
		t.Fatal(err)
	}

	if schemaRows != 1 || historyRows != 1 {
		t.Fatal(fmt.Errorf(
			"persistencia inesperada: schema=%d history=%d",
			schemaRows, historyRows,
		))
	}

	t.Log("S5-E1 PASS: DDL confirmado es visible")

	var released bool
	err = controller.QueryRow(ctx, `
		SELECT pg_advisory_unlock($1::bigint)
	`, sec006AdvisoryKey).Scan(&released)

	if err != nil || !released {
		t.Fatal("sucesor no libero advisory lock")
	}

	t.Log("S5-E1: riesgo de COMMIT obsoleto reproducido")
}

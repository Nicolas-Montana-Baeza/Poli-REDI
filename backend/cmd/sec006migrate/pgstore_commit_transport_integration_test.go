//go:build integration

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type s5e6TransportFault struct {
	net.Conn
	mode       atomic.Int32
	commitSent atomic.Bool
	triggered  atomic.Bool
}

func (c *s5e6TransportFault) Write(p []byte) (int, error) {
	mode := c.mode.Load()

	if mode != 0 {
		if !bytes.Contains(
			bytes.ToLower(p),
			[]byte("commit"),
		) {
			return 0, errors.New(
				"S5-E6B: esperaba mensaje COMMIT",
			)
		}

		if mode == 1 {
			c.triggered.Store(true)
			_ = c.Conn.Close()
			return 0, io.ErrClosedPipe
		}

		c.commitSent.Store(true)
	}

	return c.Conn.Write(p)
}

func (c *s5e6TransportFault) Read(p []byte) (int, error) {
	if c.mode.Load() == 2 && c.commitSent.Load() {
		n, err := c.Conn.Read(p)

		if n > 0 {
			// El servidor envio una respuesta, pero
			// no se entrega al protocolo del cliente.
			c.triggered.Store(true)
			_ = c.Conn.Close()
			return 0, io.ErrUnexpectedEOF
		}

		return n, err
	}

	return c.Conn.Read(p)
}

func TestSEC006S5CommitTransportCutEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S5_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero")
	}

	u, err := url.Parse(os.Getenv("SEC006_S5_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/sec006_s5_coord" ||
		u.User == nil ||
		u.User.Username() != "poliredi_owner" ||
		u.Query().Get("sslmode") != "disable" {
		t.Fatal("URL S5-E6B no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	const marker = "SEC006_E3B3C7AC_S5_EPHEMERAL_ONLY"
	const ddlAck = "public.sec006_s5_e6b_ack_lost"
	const ddlBefore = "public.sec006_s5_e6b_before_send"

	expectedSHA := strings.Repeat("c", 64)
	var clusterID string

	verify := func(conn *pgx.Conn) {
		t.Helper()

		var actual, id, version string

		err := conn.QueryRow(ctx, `
			SELECT COALESCE(
				shobj_description(oid, 'pg_database'), ''
			)
			FROM pg_database
			WHERE datname = current_database()
		`).Scan(&actual)

		if err != nil || actual != marker {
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
			t.Fatalf("PostgreSQL 16 requerido: %s %v", version, err)
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("conexiones en clusters diferentes")
		}
	}

	connect := func(db string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + db

		conn, err := pgx.Connect(ctx, target.String())
		if err != nil {
			t.Fatal(err)
		}

		verify(conn)
		return conn
	}

	observer := connect("sec006_s5_target_a")
	defer observer.Close(context.Background())

	coord := connect("sec006_s5_coord")
	defer coord.Close(context.Background())

	other := connect("sec006_s5_target_b")
	defer other.Close(context.Background())

	newWriter := func() (*pgx.Conn, *s5e6TransportFault) {
		t.Helper()

		target := *u
		target.Path = "/sec006_s5_target_a"

		cfg, err := pgx.ParseConfig(target.String())
		if err != nil {
			t.Fatal(err)
		}

		// COMMIT por mensaje simple de PostgreSQL.
		cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

		var fault *s5e6TransportFault

		cfg.DialFunc = func(
			dialCtx context.Context,
			network, address string,
		) (net.Conn, error) {
			if network != "tcp" || fault != nil {
				return nil, errors.New(
					"S5-E6B: conexion TCP inesperada",
				)
			}

			raw, err := (&net.Dialer{}).DialContext(
				dialCtx, network, address,
			)
			if err != nil {
				return nil, err
			}

			fault = &s5e6TransportFault{Conn: raw}
			return fault, nil
		}

		conn, err := pgx.ConnectConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}

		if fault == nil {
			t.Fatal("transporte no instrumentado")
		}

		verify(conn)
		return conn, fault
	}

	_, err = observer.Exec(ctx, `
		CREATE TABLE public.sec006_s5_e6_history (
			version integer PRIMARY KEY,
			sha256 text NOT NULL
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	startMigration := func(
		conn *pgx.Conn,
		ddl string,
		version int,
	) (pgx.Tx, int) {
		t.Helper()

		tx, err := conn.BeginTx(ctx, pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,
		})
		if err != nil {
			t.Fatal(err)
		}

		_, err = tx.Exec(ctx, fmt.Sprintf(
			"CREATE TABLE %s (id integer PRIMARY KEY)",
			ddl,
		))
		if err != nil {
			_ = tx.Rollback(context.Background())
			t.Fatal(err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.sec006_s5_e6_history
				(version, sha256)
			VALUES ($1, $2)
		`, version, expectedSHA)
		if err != nil {
			_ = tx.Rollback(context.Background())
			t.Fatal(err)
		}

		var pid int
		if err := tx.QueryRow(ctx, `
			SELECT pg_backend_pid()
		`).Scan(&pid); err != nil {
			t.Fatal(err)
		}

		return tx, pid
	}

	awaitGone := func(pid int) {
		t.Helper()

		deadline := time.Now().Add(8 * time.Second)

		for time.Now().Before(deadline) {
			var active bool

			err := observer.QueryRow(ctx, `
				SELECT EXISTS (
					SELECT 1
					FROM pg_stat_activity
					WHERE pid = $1
				)
			`, pid).Scan(&active)
			if err != nil {
				t.Fatal(err)
			}

			if !active {
				return
			}

			time.Sleep(50 * time.Millisecond)
		}

		t.Fatal("backend original no termino")
	}

	t.Log("S5-E6B PASS: cluster efimero verificado")

	// CASO A: cortar respuesta de COMMIT.
	writerA, faultA := newWriter()
	defer writerA.Close(context.Background())

	txA, pidA := startMigration(writerA, ddlAck, 201)

	faultA.mode.Store(2)
	commitErrA := txA.Commit(ctx)

	if commitErrA == nil ||
		!faultA.triggered.Load() ||
		!faultA.commitSent.Load() {
		t.Fatalf(
			"corte de respuesta no acreditado: %v",
			commitErrA,
		)
	}

	t.Log("S5-E6B PASS: respuesta TCP de COMMIT perdida realmente")

	awaitGone(pidA)

	evidenceA, observeErrA := s5e6Observe(
		ctx, observer, ddlAck, 201,
	)

	if s5e6Resolve(
		evidenceA,
		observeErrA,
		true,
		expectedSHA,
	) != s5e6Applied {
		t.Fatal("COMMIT confirmado no reconocido")
	}

	t.Log("S5-E6B PASS: DDL e historial confirmados pese al error TCP")

	// CASO B: cerrar socket ANTES de transmitir COMMIT.
	writerB, faultB := newWriter()
	defer writerB.Close(context.Background())

	txB, pidB := startMigration(writerB, ddlBefore, 202)

	faultB.mode.Store(1)
	commitErrB := txB.Commit(ctx)

	if commitErrB == nil ||
		!faultB.triggered.Load() ||
		faultB.commitSent.Load() {
		t.Fatalf(
			"corte antes de envio no acreditado: %v",
			commitErrB,
		)
	}

	t.Log("S5-E6B PASS: conexion cerrada antes de enviar COMMIT")

	awaitGone(pidB)

	evidenceB, observeErrB := s5e6Observe(
		ctx, observer, ddlBefore, 202,
	)

	if s5e6Resolve(
		evidenceB,
		observeErrB,
		true,
		expectedSHA,
	) != s5e6RetryEligible {
		t.Fatal("rollback tras desconexion no acreditado")
	}

	t.Log("S5-E6B PASS: backend terminado y rollback verificado")

	// Rechazar cualquier decision fundada solo
	// en el error TCP o en ausencia prematura.
	if s5e6Resolve(
		evidenceB,
		nil,
		false,
		expectedSHA,
	) != s5e6Indeterminate {
		t.Fatal("ausencia sin cierre autorizo reintento")
	}

	t.Log("S5-E6B PASS: sin cierre acreditado no se reintenta")

	_ = coord
	_ = other
}

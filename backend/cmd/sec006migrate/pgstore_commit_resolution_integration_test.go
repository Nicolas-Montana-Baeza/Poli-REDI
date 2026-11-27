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
)

type s5e6Evidence struct {
	ddlExists     bool
	historyExists bool
	historySHA256 string
}

type s5e6Decision string

const (
	s5e6Applied       s5e6Decision = "applied"
	s5e6RetryEligible s5e6Decision = "retry_eligible"
	s5e6Indeterminate s5e6Decision = "indeterminate"
)

func s5e6Resolve(
	evidence s5e6Evidence,
	observationErr error,
	originalTransactionSettled bool,
	expectedSHA256 string,
) s5e6Decision {
	if observationErr != nil {
		return s5e6Indeterminate
	}

	if evidence.ddlExists &&
		evidence.historyExists &&
		evidence.historySHA256 == expectedSHA256 {
		return s5e6Applied
	}

	if !evidence.ddlExists &&
		!evidence.historyExists &&
		originalTransactionSettled {
		return s5e6RetryEligible
	}

	return s5e6Indeterminate
}

func s5e6Observe(
	ctx context.Context,
	conn *pgx.Conn,
	ddlName string,
	version int,
) (s5e6Evidence, error) {
	var evidence s5e6Evidence

	// Observar ambos hechos con un snapshot consistente.
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return evidence, err
	}
	defer tx.Rollback(context.Background())

	err = tx.QueryRow(ctx, `
		SELECT to_regclass($1::text) IS NOT NULL
	`, ddlName).Scan(&evidence.ddlExists)
	if err != nil {
		return evidence, err
	}

	err = tx.QueryRow(ctx, `
		SELECT sha256
		FROM public.sec006_s5_e6_history
		WHERE version = $1
	`, version).Scan(&evidence.historySHA256)

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		evidence.historyExists = false
	case err != nil:
		return evidence, err
	default:
		evidence.historyExists = true
	}

	return evidence, nil
}

func TestSEC006S5CommitResolutionEphemeral(t *testing.T) {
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
		t.Fatal("URL efimera no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	const marker = "SEC006_E3B3C7AC_S5_EPHEMERAL_ONLY"
	const appliedDDL = "public.sec006_s5_e6_applied"
	const rollbackDDL = "public.sec006_s5_e6_rollback"

	expectedSHA := strings.Repeat("a", 64)
	var clusterID string

	connect := func(db string) *pgx.Conn {
		t.Helper()

		target := *u
		target.Path = "/" + db

		conn, err := pgx.Connect(ctx, target.String())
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
			t.Fatal("requiere PostgreSQL 16")
		}

		if clusterID == "" {
			clusterID = id
		} else if clusterID != id {
			t.Fatal("clusters diferentes")
		}

		return conn
	}

	coord := connect("sec006_s5_coord")
	defer coord.Close(context.Background())

	source := connect("sec006_s5_target_a")
	defer source.Close(context.Background())

	observer := connect("sec006_s5_target_a")
	defer observer.Close(context.Background())

	other := connect("sec006_s5_target_b")
	defer other.Close(context.Background())

	t.Log("S5-E6 PASS: cluster y marcadores verificados")

	// Historial simulado, creado antes de las migraciones.
	_, err = source.Exec(ctx, `
		CREATE TABLE public.sec006_s5_e6_history (
			version integer PRIMARY KEY,
			sha256 text NOT NULL
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	startMigration := func(
		ddl string,
		version int,
	) pgx.Tx {
		t.Helper()

		tx, err := source.BeginTx(ctx, pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,
		})
		if err != nil {
			t.Fatal(err)
		}

		sql := "CREATE TABLE " + ddl +
			" (id integer PRIMARY KEY)"

		if _, err := tx.Exec(ctx, sql); err != nil {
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

		return tx
	}

	// CASO 1: servidor confirma, pero la capa de
	// prueba oculta el resultado a su consumidor.
	// No se simula una desconexion TCP real.
	txApplied := startMigration(appliedDDL, 101)

	errAckSuppressed := errors.New(
		"S5-E6: ACK ocultado artificialmente",
	)

	simulatedCommit := func(tx pgx.Tx) error {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		return errAckSuppressed
	}

	err = simulatedCommit(txApplied)
	if !errors.Is(err, errAckSuppressed) {
		t.Fatalf("inyeccion de ACK inesperada: %v", err)
	}

	evidence, observationErr := s5e6Observe(
		ctx, observer, appliedDDL, 101,
	)

	if s5e6Resolve(
		evidence, observationErr, false, expectedSHA,
	) != s5e6Applied {
		t.Fatal("migracion confirmada no reconocida")
	}

	t.Log("S5-E6 PASS: ACK simulado perdido; migracion aplicada reconocida")

	// CASO 2: transaccion sigue abierta.
	// La ausencia de cambios visibles NO demuestra rollback.
	txRollback := startMigration(rollbackDDL, 102)

	evidence, observationErr = s5e6Observe(
		ctx, observer, rollbackDDL, 102,
	)

	if s5e6Resolve(
		evidence, observationErr, false, expectedSHA,
	) != s5e6Indeterminate {
		t.Fatal("ausencia prematura interpretada como rollback")
	}

	t.Log("S5-E6 PASS: ausencia con transaccion viva es indeterminada")

	// Confirmar ROLLBACK y volver a observar.
	if err := txRollback.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	evidence, observationErr = s5e6Observe(
		ctx, observer, rollbackDDL, 102,
	)

	if s5e6Resolve(
		evidence, observationErr, true, expectedSHA,
	) != s5e6RetryEligible {
		t.Fatal("rollback acreditado no reconocido")
	}

	t.Log("S5-E6 PASS: rollback acreditado permite reintento controlado")

	// CASO 3: observador inaccesible.
	unavailable := connect("sec006_s5_target_a")
	if err := unavailable.Close(ctx); err != nil {
		t.Fatal(err)
	}

	evidence, observationErr = s5e6Observe(
		ctx, unavailable, appliedDDL, 101,
	)

	if observationErr == nil ||
		s5e6Resolve(
			evidence, observationErr, false, expectedSHA,
		) != s5e6Indeterminate {
		t.Fatal("observacion fallida no detuvo recuperacion")
	}

	t.Log("S5-E6 PASS: observador inaccesible obliga a detenerse")

	// Evidencia parcial o checksum incorrecto
	// tampoco autoriza reintento automatico.
	cases := []s5e6Evidence{
		{ddlExists: true},
		{
			ddlExists:     true,
			historyExists: true,
			historySHA256: strings.Repeat("b", 64),
		},
		{
			ddlExists:     false,
			historyExists: true,
			historySHA256: expectedSHA,
		},
	}

	for _, partial := range cases {
		if s5e6Resolve(
			partial, nil, true, expectedSHA,
		) != s5e6Indeterminate {
			t.Fatal("evidencia inconsistente autorizo reintento")
		}
	}

	t.Log("S5-E6 PASS: evidencia parcial o checksum incorrecto obliga a detenerse")

	_ = coord
	_ = other
}

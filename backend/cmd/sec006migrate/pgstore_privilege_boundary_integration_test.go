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

func TestSEC006S5E7PrivilegeBoundaryEphemeral(t *testing.T) {
	if os.Getenv("SEC006_S5_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero")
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

		var actual, id, version string

		err = conn.QueryRow(ctx, `
			SELECT COALESCE(
				shobj_description(oid, 'pg_database'), ''
			)
			FROM pg_database
			WHERE datname = current_database()
		`).Scan(&actual)
		if err != nil || actual != marker {
			_ = conn.Close(context.Background())
			t.Fatal("base sin marcador efimero")
		}

		err = conn.QueryRow(ctx, `
			SELECT system_identifier::text
			FROM pg_control_system()
		`).Scan(&id)
		if err != nil || id == "" {
			t.Fatal("identidad de cluster no verificada")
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
			t.Fatal("conexiones en clusters diferentes")
		}

		return conn
	}

	owner := connect("sec006_s5_target_a")
	defer owner.Close(context.Background())

	restricted := connect("sec006_s5_target_a")
	defer restricted.Close(context.Background())

	coordinator := connect("sec006_s5_target_a")
	defer coordinator.Close(context.Background())

	t.Log("S5-E7 PASS: cluster efimero y principal verificados")

	var isSuperuser bool
	err = owner.QueryRow(ctx, `
		SELECT rolsuper
		FROM pg_roles
		WHERE rolname = current_user
	`).Scan(&isSuperuser)

	if err != nil || !isSuperuser {
		t.Fatal("el propietario de prueba debe ser superusuario efimero")
	}

	exec := func(conn *pgx.Conn, sql string) {
		t.Helper()

		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	exec(owner, `
		CREATE ROLE sec006_e7_restricted
			NOLOGIN NOINHERIT
			NOSUPERUSER NOCREATEDB NOCREATEROLE
			NOREPLICATION NOBYPASSRLS
	`)

	exec(owner, `
		CREATE SCHEMA sec006_e7_guarded
	`)

	exec(owner, `
		REVOKE ALL ON SCHEMA sec006_e7_guarded
		FROM PUBLIC
	`)

	exec(owner, `
		GRANT USAGE ON SCHEMA sec006_e7_guarded
		TO sec006_e7_restricted
	`)

	exec(owner, `
		CREATE TABLE sec006_e7_guarded.fence (
			id integer PRIMARY KEY,
			epoch bigint NOT NULL
		)
	`)

	exec(owner, `
		INSERT INTO sec006_e7_guarded.fence
		VALUES (1, 1)
	`)

	exec(owner, `
		CREATE TABLE sec006_e7_guarded.history (
			version integer PRIMARY KEY
		)
	`)

	exec(owner, `
		GRANT SELECT ON
			sec006_e7_guarded.fence,
			sec006_e7_guarded.history
		TO sec006_e7_restricted
	`)

	exec(restricted, `
		SET ROLE sec006_e7_restricted
	`)

	var currentUser string
	err = restricted.QueryRow(ctx, `
		SELECT current_user::text
	`).Scan(&currentUser)

	if err != nil || currentUser != "sec006_e7_restricted" {
		t.Fatal("rol restringido no asumido")
	}

	expectDenied := func(sql string) {
		t.Helper()

		_, err := restricted.Exec(ctx, sql)

		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) ||
			pgErr.Code != "42501" {
			t.Fatalf(
				"se esperaba SQLSTATE 42501; recibido: %v",
				err,
			)
		}
	}

	expectDenied(`
		CREATE TABLE sec006_e7_guarded.illicit (
			id integer
		)
	`)

	expectDenied(`
		INSERT INTO sec006_e7_guarded.history
		VALUES (1)
	`)

	t.Log("S5-E7 PASS: rol restringido sin DDL ni historial")

	expectDenied(`
		UPDATE sec006_e7_guarded.fence
		SET epoch = 2 WHERE id = 1
	`)

	t.Log("S5-E7 PASS: rol restringido no altera fencing")

	// SELECT simple permitido, pero FOR UPDATE
	// exige privilegios adicionales.
	var epoch int64

	err = restricted.QueryRow(ctx, `
		SELECT epoch
		FROM sec006_e7_guarded.fence
		WHERE id = 1
	`).Scan(&epoch)

	if err != nil || epoch != 1 {
		t.Fatal("lectura limitada incorrecta")
	}

	expectDenied(`
		SELECT epoch
		FROM sec006_e7_guarded.fence
		WHERE id = 1
		FOR UPDATE
	`)

	t.Log("S5-E7 PASS: FOR UPDATE requiere privilegios adicionales")

	// El advisory lock es cooperativo.
	// Mantenerlo NO bloquea automaticamente DDL.
	var acquired bool

	err = coordinator.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&acquired)

	if err != nil || !acquired {
		t.Fatal("coordinador no obtuvo advisory lock")
	}

	defer func() {
		unlockCtx, stop := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer stop()

		_, _ = coordinator.Exec(
			unlockCtx,
			`SELECT pg_advisory_unlock($1::bigint)`,
			sec006AdvisoryKey,
		)
	}()

	var ownerAcquired bool

	err = owner.QueryRow(ctx, `
		SELECT pg_try_advisory_lock($1::bigint)
	`, sec006AdvisoryKey).Scan(&ownerAcquired)

	if err != nil || ownerAcquired {
		t.Fatal("advisory lock no mantenido")
	}

	// Se ejecuta DDL directo sin consultar fence.
	exec(owner, `
		CREATE TABLE sec006_e7_guarded.direct_ddl (
			id integer PRIMARY KEY
		)
	`)

	var exists bool

	err = owner.QueryRow(ctx, `
		SELECT to_regclass(
			'sec006_e7_guarded.direct_ddl'
		) IS NOT NULL
	`).Scan(&exists)

	if err != nil || !exists {
		t.Fatal("DDL directo no persistio")
	}

	err = owner.QueryRow(ctx, `
		SELECT epoch
		FROM sec006_e7_guarded.fence
		WHERE id = 1
	`).Scan(&epoch)

	if err != nil || epoch != 1 {
		t.Fatal("fencing inesperadamente alterado")
	}

	t.Log("S5-E7 PASS: advisory lock no impide DDL directo")

	// El propietario tambien puede modificar
	// la fila de fencing fuera del protocolo.
	exec(owner, `
		UPDATE sec006_e7_guarded.fence
		SET epoch = 2
		WHERE id = 1
	`)

	err = owner.QueryRow(ctx, `
		SELECT epoch
		FROM sec006_e7_guarded.fence
		WHERE id = 1
	`).Scan(&epoch)

	if err != nil || epoch != 2 {
		t.Fatal("privilegio de propietario no demostrado")
	}

	t.Log("S5-E7 PASS: propietario modifica fencing sin protocolo")
}

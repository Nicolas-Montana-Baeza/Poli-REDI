//go:build integration

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006MigratorAdapterEphemeral(t *testing.T) {
	if os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("SEC006_ADAPTER_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL auxiliar efimero")
	}

	raw := os.Getenv("SEC006_ADAPTER_TEST_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_adapter_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("SEC006: conexion de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 120*time.Second,
	)
	defer cancel()

	conn, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())

	var databaseName, marker string

	err = conn.QueryRow(ctx, `
		SELECT
			datname,
			COALESCE(
				shobj_description(oid, 'pg_database'),
				''
			)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&databaseName, &marker)

	if err != nil ||
		databaseName != "sec006_adapter_probe" ||
		marker != "SEC006_E3B3C7Q_EPHEMERAL_ONLY" {
		t.Fatal("base auxiliar sin marcador de seguridad")
	}

	second, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close(context.Background())

	t.Run("bloqueo_entre_conexiones", func(t *testing.T) {
		err := withMigrationLock(
			ctx, conn,
			func(*migrationSession) error {
				otherErr := withMigrationLock(
					ctx, second,
					func(*migrationSession) error {
						return errors.New(
							"segunda conexion obtuvo bloqueo",
						)
					},
				)

				if !errors.Is(
					otherErr, errMigrationBusy,
				) {
					return fmt.Errorf(
						"bloqueo concurrente: %v",
						otherErr,
					)
				}

				return nil
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		// Debe poder adquirirse despues de liberarlo.
		err = withMigrationLock(
			ctx, second,
			func(*migrationSession) error {
				return nil
			},
		)
		if err != nil {
			t.Fatalf("bloqueo no liberado: %v", err)
		}
	})

	t.Run("rechazar_rol_api", func(t *testing.T) {
		_, err := conn.Exec(
			ctx, "SET ROLE poliredi_app",
		)
		if err != nil {
			t.Fatal(err)
		}

		checkErr := withMigrationLock(
			ctx, conn,
			func(*migrationSession) error {
				return errors.New(
					"rol API ingreso al migrador",
				)
			},
		)

		_, resetErr := conn.Exec(ctx, "RESET ROLE")
		if resetErr != nil {
			t.Fatal(resetErr)
		}

		if checkErr == nil {
			t.Fatal("rol API aceptado")
		}
	})

	t.Run("historial_ausente", func(t *testing.T) {
		err := withMigrationLock(
			ctx, conn,
			func(s *migrationSession) error {
				_, err := s.readHistory(ctx)

				if !errors.Is(
					err, errHistoryNotReady,
				) {
					return fmt.Errorf(
						"historial ausente: %v", err,
					)
				}

				return nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	})

	// El esquema de historial se crea SOLO en la base
	// auxiliar y exclusivamente para esta prueba.
	_, err = conn.Exec(ctx, `
		CREATE TABLE public.sec006_schema_migrations (
            version integer PRIMARY KEY
                CHECK (version BETWEEN 16 AND 25),
            filename text NOT NULL UNIQUE,
            sha256 char(64) NOT NULL
                CHECK (sha256 ~ '^[0-9a-f]{64}$'),
            applied_at timestamptz NOT NULL DEFAULT now()
        )
	`)
	if err != nil {
		t.Fatal(err)
	}

	const successfulSQL = `BEGIN;
CREATE TABLE public.sec006_adapter_atomic (
	id integer PRIMARY KEY
);
COMMIT;
`

	const failingSQL = `BEGIN;
CREATE TABLE public.sec006_adapter_rollback (
	id integer PRIMARY KEY
);
SELECT 1 / 0;
COMMIT;
`

	var plan []migration

	for i := 0; i < 10; i++ {
		number := firstMigration + i

		sqlText := "BEGIN;\nSELECT 1;\nCOMMIT;\n"

		switch i {
		case 0:
			sqlText = successfulSQL
		case 1:
			sqlText = failingSQL
		}

		plan = append(plan, migration{
			Number: number,
			Filename: fmt.Sprintf(
				"PG16_%04d_sec006_probe.sql",
				number,
			),
			SHA256: fmt.Sprintf(
				"%x",
				sha256.Sum256([]byte(sqlText)),
			),
			Bytes: len(sqlText),
		})
	}

	t.Run("commit_y_registro_atomico", func(t *testing.T) {
		err := withMigrationLock(
			ctx, conn,
			func(s *migrationSession) error {
				if err := s.applyNext(
					ctx,
					plan,
					plan[0],
					[]byte(successfulSQL),
				); err != nil {
					return err
				}

				history, err := s.readHistory(ctx)
				if err != nil {
					return err
				}

				if len(history) != 1 ||
					history[0].Number != 16 ||
					history[0].SHA256 != plan[0].SHA256 {
					return fmt.Errorf(
						"historial inesperado: %+v",
						history,
					)
				}

				return nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		var exists bool

		err = conn.QueryRow(ctx, `
			SELECT to_regclass(
				'public.sec006_adapter_atomic'
			) IS NOT NULL
		`).Scan(&exists)

		if err != nil || !exists {
			t.Fatal("objeto no persistio junto al historial")
		}
	})

	t.Run("rollback_sql_y_historial", func(t *testing.T) {
		err := withMigrationLock(
			ctx, conn,
			func(s *migrationSession) error {
				applyErr := s.applyNext(
					ctx,
					plan,
					plan[1],
					[]byte(failingSQL),
				)

				if applyErr == nil {
					return errors.New(
						"migracion defectuosa aceptada",
					)
				}

				return nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		var exists bool
		var count int

		err = conn.QueryRow(ctx, `
			SELECT
				to_regclass(
					'public.sec006_adapter_rollback'
				) IS NOT NULL,
				(
					SELECT count(*)
					FROM public.sec006_schema_migrations
				)
		`).Scan(&exists, &count)

		if err != nil || exists || count != 1 {
			t.Fatalf(
				"rollback incorrecto: existe=%v historial=%d err=%v",
				exists, count, err,
			)
		}
	})

	t.Run("rechazar_sql_alterado", func(t *testing.T) {
		modified := []byte(
			strings.Replace(
				failingSQL,
				"SELECT 1 / 0;",
				"SELECT 1;",
				1,
			),
		)

		err := withMigrationLock(
			ctx, conn,
			func(s *migrationSession) error {
				applyErr := s.applyNext(
					ctx,
					plan,
					plan[1],
					modified,
				)

				if applyErr == nil {
					return errors.New(
						"SQL alterado aceptado",
					)
				}

				return nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	})
}

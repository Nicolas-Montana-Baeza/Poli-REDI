//go:build integration

package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006RealMigrationsEphemeral(t *testing.T) {
	if os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("SEC006_REAL_MIGRATIONS_EPHEMERAL") != "1" {
		t.Skip("solo para PostgreSQL efimero")
	}

	raw := os.Getenv("SEC006_REAL_MIGRATIONS_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_real_migrations_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		180*time.Second,
	)
	defer cancel()

	conn, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())

	var marker string

	err = conn.QueryRow(ctx, `
		SELECT COALESCE(
			shobj_description(oid, 'pg_database'),
			''
		)
		FROM pg_database
		WHERE datname = current_database()
	`).Scan(&marker)

	if err != nil ||
		marker != "SEC006_E3B3C7R_EPHEMERAL_ONLY" {
		t.Fatal("marcador de base efimera incorrecto")
	}

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	if len(plan) != 10 {
		t.Fatalf("plan incompleto: %d", len(plan))
	}

	readSQL := func(item migration) ([]byte, error) {
		return os.ReadFile(filepath.Join(
			repositoryRoot(),
			"database",
			"postgres",
			"migrations",
			item.Filename,
		))
	}

	err = withMigrationLock(
		ctx,
		conn,
		func(s *migrationSession) error {
			history, err := s.readHistory(ctx)
			if err != nil {
				return err
			}

			if len(history) != 0 {
				return fmt.Errorf(
					"la base de prueba no inicia vacia",
				)
			}

			// No se permite comenzar en 0017.
			skippedSQL, err := readSQL(plan[1])
			if err != nil {
				return err
			}

			if err := s.applyNext(
				ctx,
				plan,
				plan[1],
				skippedSQL,
			); err == nil {
				return fmt.Errorf(
					"se acepto saltar 0016",
				)
			}

			// Tampoco se permite alterar 0016.
			firstSQL, err := readSQL(plan[0])
			if err != nil {
				return err
			}

			changed := append(
				append([]byte(nil), firstSQL...),
				[]byte("\n-- modificado\n")...,
			)

			if err := s.applyNext(
				ctx,
				plan,
				plan[0],
				changed,
			); err == nil {
				return fmt.Errorf(
					"se acepto SQL alterado",
				)
			}

			// Aplicar los diez SQL originales.
			for index, item := range plan {
				data, err := readSQL(item)
				if err != nil {
					return err
				}

				if err := s.applyNext(
					ctx,
					plan,
					item,
					data,
				); err != nil {
					return fmt.Errorf(
						"fallo migracion %04d: %w",
						item.Number,
						err,
					)
				}

				history, err := s.readHistory(ctx)
				if err != nil {
					return err
				}

				if len(history) != index+1 {
					return fmt.Errorf(
						"historial incompleto tras %04d",
						item.Number,
					)
				}

				t.Logf(
					"PASS: migracion real %04d",
					item.Number,
				)
			}

			history, err = s.readHistory(ctx)
			if err != nil {
				return err
			}

			pending, err := pendingMigrations(
				plan,
				history,
			)
			if err != nil {
				return err
			}

			if len(pending) != 0 {
				return fmt.Errorf(
					"quedan %d migraciones pendientes",
					len(pending),
				)
			}

			// Repetir una migracion aplicada
			// debe producir un rechazo.
			firstSQL, err = readSQL(plan[0])
			if err != nil {
				return err
			}

			if err := s.applyNext(
				ctx,
				plan,
				plan[0],
				firstSQL,
			); err == nil {
				return fmt.Errorf(
					"se permitio reaplicar 0016",
				)
			}

			return nil
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	// Comprobar desde fuera de la sesion bloqueada
	// que el historial quedo confirmado.
	var count int

	err = conn.QueryRow(ctx, `
		SELECT count(*)
		FROM public.sec006_schema_migrations
	`).Scan(&count)

	if err != nil || count != 10 {
		t.Fatalf(
			"historial final=%d error=%v",
			count,
			err,
		)
	}

	t.Log("PASS: diez migraciones confirmadas")
	t.Log("PASS: historial completo y sin duplicados")
}

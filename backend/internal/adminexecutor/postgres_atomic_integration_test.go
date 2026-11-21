//go:build integration

package adminexecutor

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"poli-redi-api/internal/models"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func atomicEphemeralURL(
	t *testing.T,
	name string,
	user string,
) *url.URL {
	t.Helper()

	raw := os.Getenv(name)
	u, err := url.Parse(raw)

	if err != nil ||
		(u.Scheme != "postgres" &&
			u.Scheme != "postgresql") ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/poliredi" ||
		u.User == nil ||
		u.User.Username() != user {
		t.Fatalf(
			"%s debe apuntar al PostgreSQL efimero autorizado",
			name,
		)
	}

	return u
}

func TestSEC006AtomicPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_EXECUTOR_EPHEMERAL") != "1" {
		t.Skip("solo PostgreSQL 16 efimero")
	}

	appURL := atomicEphemeralURL(
		t, "DATABASE_URL", "poliredi_app",
	)
	executorURL := atomicEphemeralURL(
		t,
		"SEC006_EXECUTOR_DATABASE_URL",
		executorLoginRole,
	)

	if appURL.Port() != executorURL.Port() {
		t.Fatal("ambas conexiones deben usar la misma base efimera")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 45*time.Second,
	)
	defer cancel()

	appDB, err := sql.Open("pgx", appURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer appDB.Close()

	executorDB, err := sql.Open(
		"pgx", executorURL.String(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer executorDB.Close()

	if err := appDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := executorDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	lookup := func(email string) int {
		t.Helper()

		var id int
		err := appDB.QueryRowContext(
			ctx,
			`SELECT id
			 FROM public.users
			 WHERE email = $1`,
			email,
		).Scan(&id)

		if err != nil || id <= 0 {
			t.Fatalf("fixture %s: %v", email, err)
		}

		return id
	}

	actorID := lookup(
		"sec006-atomic-go-actor@example.invalid",
	)
	targetID := lookup(
		"sec006-atomic-go-target@example.invalid",
	)
	rollbackID := lookup(
		"sec006-atomic-go-rollback@example.invalid",
	)

	operator, err := NewPostgresOperator(executorDB)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("snapshot_confirmado", func(t *testing.T) {
		role, err := operator.ChangeRoleSnapshot(
			ctx, actorID, targetID,
			true, "Promocion atomica Go",
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := validateRoleSnapshot(
			role, actorID, targetID,
			true, "Promocion atomica Go",
		); err != nil {
			t.Fatal(err)
		}

		access, err := operator.ChangeAccessSnapshot(
			ctx, actorID, targetID,
			true, "Bloqueo atomico Go",
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := validateAccessSnapshot(
			access, actorID, targetID,
			true, "Bloqueo atomico Go",
		); err != nil {
			t.Fatal(err)
		}

		var isAdmin, isBlocked bool

		err = appDB.QueryRowContext(
			ctx,
			`SELECT is_admin, is_blocked
			 FROM public.users
			 WHERE id = $1`,
			targetID,
		).Scan(&isAdmin, &isBlocked)

		if err != nil || !isAdmin || !isBlocked {
			t.Fatalf(
				"resultado no persistido: admin=%v blocked=%v err=%v",
				isAdmin, isBlocked, err,
			)
		}

		for _, table := range []string{
			"public.user_role_audit",
			"public.user_access_audit",
		} {
			var count int

			query := "SELECT count(*) FROM " +
				table + " WHERE target_user_id = $1"

			err := appDB.QueryRowContext(
				ctx, query, targetID,
			).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"auditoria %s: count=%d err=%v",
					table, count, err,
				)
			}
		}
	})

	checkRollback := func(t *testing.T) {
		t.Helper()

		var isAdmin bool
		err := appDB.QueryRowContext(
			ctx,
			`SELECT is_admin
			 FROM public.users
			 WHERE id = $1`,
			rollbackID,
		).Scan(&isAdmin)

		if err != nil || isAdmin {
			t.Fatalf(
				"modificacion persistida tras rollback: %v",
				err,
			)
		}

		var audits int
		err = appDB.QueryRowContext(
			ctx,
			`SELECT count(*)
			 FROM public.user_role_audit
			 WHERE target_user_id = $1`,
			rollbackID,
		).Scan(&audits)

		if err != nil || audits != 0 {
			t.Fatalf(
				"auditoria persistida tras rollback: count=%d err=%v",
				audits, err,
			)
		}
	}

	t.Run("rollback_explicito", func(t *testing.T) {
		tx, err := beginCheckedTransaction(
			ctx,
			executorDB,
			&sql.TxOptions{
				Isolation: sql.LevelSerializable,
			},
		)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()

		if err := activateTransactionRole(
			ctx, tx, executorWriteRole,
		); err != nil {
			t.Fatal(err)
		}

		var data []byte
		reason := "Promocion que sera revertida"

		err = tx.QueryRowContext(
			ctx,
			sqlChangeAdminRoleSnapshot,
			actorID,
			rollbackID,
			true,
			reason,
		).Scan(&data)
		if err != nil {
			t.Fatal(err)
		}

		var result models.AdminUserRoleResult

		if err := decodeAtomicSnapshot(
			data, &result,
		); err != nil {
			t.Fatal(err)
		}

		if err := validateRoleSnapshot(
			result,
			actorID, rollbackID,
			true, reason,
		); err != nil {
			t.Fatal(err)
		}

		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}

		checkRollback(t)
	})

	t.Run("validacion_fallida_revierte", func(t *testing.T) {
		callbackInvoked := false

		err := operator.changeAtomic(
			ctx,
			actorID,
			rollbackID,
			true,
			"Validacion deliberadamente fallida",
			sqlChangeAdminRoleSnapshot,
			func(data []byte) error {
				callbackInvoked = true

				if len(data) == 0 {
					t.Fatal("snapshot no recibido")
				}

				// Simula un snapshot rechazado antes
				// de permitir el COMMIT.
				return ErrUnavailable
			},
		)

		if !callbackInvoked ||
			!errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"validacion fallida no bloqueada: %v",
				err,
			)
		}

		checkRollback(t)
	})

	t.Log("SEC-006 S5D4B2F2D2C2: POSTGRESQL ATOMICO GO PASS")
}

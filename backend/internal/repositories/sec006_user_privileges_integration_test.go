//go:build integration

package repositories

import (
	"context"
	"errors"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"poli-redi-api/internal/database"
)

func TestSEC006UserPrivilegesPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_S5D4A") != "1" {
		t.Skip("requiere PostgreSQL efimero S5D4A")
	}

	parsed, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" {
		t.Fatal("solo PostgreSQL efimero local")
	}

	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	ctx := context.Background()

	tenant := "a1234567-1234-1234-1234-123456789abc"
	oid := "e1234567-1111-4222-8333-76543210abc1"

	user, err := ResolveEntraUser(
		tenant,
		oid,
		"sec006-s5d4a@example.invalid",
		"Usuario SEC006 S5D4A",
	)
	if err != nil {
		t.Fatalf("alta Entra restringida: %v", err)
	}

	if user.ID <= 0 ||
		user.IsAdmin ||
		user.IsBlocked ||
		user.TenantID != tenant ||
		user.OID != oid {
		t.Fatalf("alta Entra incorrecta: %+v", user)
	}

	updated, err := UpdateUserRUT(user.ID, "98765432-1")
	if err != nil {
		t.Fatalf("actualizacion RUT: %v", err)
	}

	if updated.ID != user.ID ||
		updated.RUT != "98765432-1" ||
		updated.IsAdmin ||
		updated.IsBlocked ||
		updated.TenantID != tenant ||
		updated.OID != oid {
		t.Fatalf("actualizacion altero identidad: %+v", updated)
	}

	// El modo desarrollo tambien debe crear usuarios
	// sin insertar explicitamente is_admin/is_blocked.
	devUser, err := GetOrCreateUserByEmail(
		"sec006-s5d4a-dev@example.invalid",
		"Usuario de prueba DEV",
	)
	if err != nil {
		t.Fatalf("alta DEV restringida: %v", err)
	}
	if devUser.ID <= 0 || devUser.IsAdmin || devUser.IsBlocked {
		t.Fatalf("alta DEV inesperada: %+v", devUser)
	}

	forbidden := []struct {
		name  string
		query string
	}{
		{
			"admin",
			"UPDATE users SET is_admin=true WHERE id=$1",
		},
		{
			"bloqueo",
			"UPDATE users SET is_blocked=true WHERE id=$1",
		},
		{
			"tenant",
			"UPDATE users SET tenant_id='a1234567-1234-1234-1234-123456789abc' WHERE id=$1",
		},
		{
			"oid",
			"UPDATE users SET entra_oid='b1234567-1234-1234-1234-123456789abc' WHERE id=$1",
		},
	}

	for _, tc := range forbidden {
		t.Run(tc.name, func(t *testing.T) {
			_, err := database.DB.ExecContext(
				ctx, tc.query, user.ID,
			)

			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) ||
				pgErr.Code != "42501" {
				t.Fatalf(
					"se esperaba 42501, obtenido %v", err,
				)
			}
		})
	}
}

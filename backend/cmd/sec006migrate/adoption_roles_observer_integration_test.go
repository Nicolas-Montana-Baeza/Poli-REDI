//go:build integration

package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSEC006RoleCatalogEphemeral(t *testing.T) {
	if os.Getenv("SEC006_ROLE_CATALOG_EPHEMERAL") != "1" {
		t.Skip("requiere cluster efimero autorizado")
	}

	phase := os.Getenv("SEC006_ROLE_CATALOG_PHASE")

	switch phase {
	case "empty", "complete", "login", "extra":
	default:
		t.Fatal("fase de prueba no autorizada")
	}

	raw := os.Getenv("SEC006_ROLE_CATALOG_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.Path != "/sec006_role_probe" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_owner" {
		t.Fatal("URL de prueba no autorizada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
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
		marker != "SEC006_E3B3C7Z_EPHEMERAL_ONLY" {
		t.Fatal("base efimera no verificada")
	}

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())

	inventory, err := observeSEC006RoleInventoryTx(
		ctx, tx,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !inventory.Complete {
		t.Fatal("inventario no completado")
	}

	issues := reviewSEC006RoleContract(inventory)

	switch phase {
	case "empty":
		for _, expected := range sec006ExpectedRoles {
			if inventory.Roles[expected.Name].Exists {
				t.Fatalf(
					"rol inesperado: %s",
					expected.Name,
				)
			}
		}

		if len(inventory.Memberships) != 0 ||
			len(issues) != 0 {
			t.Fatalf(
				"estado inicial: roles=%v, issues=%v",
				inventory.Memberships,
				issues,
			)
		}

	case "complete":
		for _, expected := range sec006ExpectedRoles {
			if !inventory.Roles[expected.Name].Exists {
				t.Fatalf(
					"rol faltante: %s",
					expected.Name,
				)
			}
		}

		if len(issues) != 0 {
			t.Fatalf(
				"roles reales incompatibles: %v",
				issues,
			)
		}

		if len(inventory.Memberships) != 1 {
			t.Fatalf(
				"membresias inesperadas: %+v",
				inventory.Memberships,
			)
		}

	case "login":
		role := inventory.Roles["poliredi_admin_executor"]

		if !role.Exists || !role.CanLogin {
			t.Fatal("LOGIN indebido no observado")
		}

		if !strings.Contains(
			strings.Join(issues, "; "),
			"poliredi_admin_executor: LOGIN inesperado",
		) {
			t.Fatalf(
				"LOGIN inseguro no rechazado: %v",
				issues,
			)
		}

	case "extra":
		found := false

		for _, membership := range inventory.Memberships {
			if membership.Role == "pg_read_all_data" &&
				membership.Member ==
					"poliredi_admin_executor" {
				found = true
			}
		}

		if !found {
			t.Fatal("membresia externa no observada")
		}

		if !strings.Contains(
			strings.Join(issues, "; "),
			"membresia no autorizada:",
		) {
			t.Fatalf(
				"membresia externa aceptada: %v",
				issues,
			)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	t.Logf(
		"PASS: inventario real fase %s",
		phase,
	)
}

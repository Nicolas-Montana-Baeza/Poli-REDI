//go:build integration

package database

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"
)

func TestSEC006AdminStartupBarrierIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero")
	}

	raw := os.Getenv("DATABASE_URL")
	parsed, err := url.Parse(raw)

	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" ||
		parsed.User == nil ||
		parsed.User.Username() != "poliredi_app" ||
		parsed.Path != "/poliredi" {
		t.Fatal("base efimera invalida")
	}

	db, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.PingContext(
		context.Background(),
	); err != nil {
		t.Fatal(err)
	}

	err = CheckSEC006AdminStartup(
		context.Background(), db,
	)

	if !errors.Is(err, ErrSEC006AdminBridgeRequired) {
		t.Fatalf(
			"arranque sobre esquema endurecido permitido: %v",
			err,
		)
	}

	t.Log("SEC-006 S5D4B2F1: BARRERA DE ARRANQUE PASS")
}

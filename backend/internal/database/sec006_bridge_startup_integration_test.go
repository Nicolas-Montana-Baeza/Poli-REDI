//go:build integration

package database

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func sec006C3TestURL(
	t *testing.T,
	key string,
	expectedLogin string,
) string {
	t.Helper()

	raw := os.Getenv(key)
	u, err := url.Parse(raw)
	if err != nil || u == nil || u.User == nil {
		t.Fatalf("%s: URL efimera invalida", key)
	}

	if u.Scheme != "postgres" &&
		u.Scheme != "postgresql" {
		t.Fatalf("%s: esquema de conexion invalido", key)
	}

	if u.User.Username() != expectedLogin ||
		strings.TrimPrefix(u.Path, "/") != "poliredi" ||
		u.Port() == "" {
		t.Fatalf("%s: principal o base inesperados", key)
	}

	host := u.Hostname()
	ip := net.ParseIP(host)

	if host != "localhost" &&
		(ip == nil || !ip.IsLoopback()) {
		t.Fatalf("%s: servidor no local", key)
	}

	return raw
}

func TestSEC006BridgeStartupPostgresIntegration(
	t *testing.T,
) {
	for _, key := range []string{
		"POLIREDI_3C_ISOLATED",
		"POLIREDI_SEC006_EPHEMERAL",
		"POLIREDI_SEC006_EXECUTOR_EPHEMERAL",
	} {
		if os.Getenv(key) != "1" {
			t.Skip("requiere PostgreSQL efimero aislado")
		}
	}

	publicURL := sec006C3TestURL(
		t, "DATABASE_URL", "poliredi_app",
	)
	executorURL := sec006C3TestURL(
		t,
		"SEC006_EXECUTOR_DATABASE_URL",
		"poliredi_admin_executor_login",
	)

	ctx, cancel := context.WithTimeout(
		context.Background(), 20*time.Second,
	)
	defer cancel()

	publicDB, err := sql.Open("pgx", publicURL)
	if err != nil {
		t.Fatal("no se pudo abrir la conexion publica")
	}
	defer publicDB.Close()

	executorDB, err := sql.Open("pgx", executorURL)
	if err != nil {
		t.Fatal("no se pudo abrir la conexion del ejecutor")
	}
	defer executorDB.Close()

	if err := publicDB.PingContext(ctx); err != nil {
		t.Fatal("conexion publica no disponible")
	}
	if err := executorDB.PingContext(ctx); err != nil {
		t.Fatal("conexion del ejecutor no disponible")
	}

	t.Run("conexion_publica_admitida", func(t *testing.T) {
		if err := CheckSEC006BridgeStartup(
			ctx, publicDB,
		); err != nil {
			t.Fatalf(
				"conexion publica segura rechazada: %v",
				err,
			)
		}
	})

	t.Run("ejecutor_rechazado_como_conexion_publica",
		func(t *testing.T) {
			err := CheckSEC006BridgeStartup(
				ctx, executorDB,
			)

			if !errors.Is(
				err, ErrSEC006BridgeStartupNotReady,
			) {
				t.Fatalf(
					"conexion no publica aceptada: %v",
					err,
				)
			}
		},
	)

	if t.Failed() {
		return
	}

	t.Log(
		"SEC-006 S5D4B2F2E3B3C3: " +
			"POSTGRESQL READINESS E2E PASS",
	)
}

//go:build integration

package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"database/sql"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/models"
)

const e2aActorOID = "c0000000-0000-4000-8000-0000000024d1"

type e2aExchanger struct {
	received  string
	delegated string
	calls     int
}

func (e *e2aExchanger) Exchange(
	ctx context.Context,
	publicToken string,
) (string, error) {
	e.calls++
	e.received = publicToken

	if publicToken != "public.jwt.signature" {
		return "", errors.New("assertion inesperada")
	}

	return e.delegated, nil
}

func TestSEC006PrivateTLSPostgresEndToEnd(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_EXECUTOR_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero")
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")

	appURL := c3cURL(
		t, "DATABASE_URL", "poliredi_app",
	)
	executorURL := c3cURL(
		t, "SEC006_EXECUTOR_DATABASE_URL",
		executorLoginRole,
	)

	if appURL.Port() != executorURL.Port() {
		t.Fatal("las conexiones usan bases diferentes")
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
			`SELECT id FROM public.users WHERE email=$1`,
			email,
		).Scan(&id)

		if err != nil || id <= 0 {
			t.Fatalf("fixture ausente: %v", err)
		}
		return id
	}

	actorID := lookup("sec006-tls-actor@example.invalid")
	targetID := lookup("sec006-tls-target@example.invalid")

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	issuer := "https://login.microsoftonline.com/" +
		c3cTenant + "/v2.0"

	verifier, err := NewEntraJWTVerifier(
		c3cTenant,
		issuer,
		c3cAudience,
		c3cClient,
		func(token *jwt.Token) (any, error) {
			return &key.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	directory, err := NewPostgresDirectory(executorDB)
	if err != nil {
		t.Fatal(err)
	}

	operator, err := NewPostgresOperator(executorDB)
	if err != nil {
		t.Fatal(err)
	}

	service, err := New(
		c3cTenant, verifier, directory, operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewUnstartedServer(handler)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{
		MinVersion: tls.VersionTLS13,
	}
	server.StartTLS()
	defer server.Close()

	host, _, err := net.SplitHostPort(
		server.Listener.Addr().String(),
	)
	if err != nil ||
		net.ParseIP(host) == nil ||
		!net.ParseIP(host).IsLoopback() {
		t.Fatal("listener fuera de loopback")
	}

	client, err := adminbridge.NewPrivateExecutorHTTPClient(
		server.URL,
		server.Client().Transport,
	)
	if err != nil {
		t.Fatal(err)
	}

	delegatedToken := c3cToken(
		t, key, e2aActorOID,
	)

	exchanger := &e2aExchanger{
		delegated: delegatedToken,
	}

	bridge, err := adminbridge.New(
		exchanger, client,
	)
	if err != nil {
		t.Fatal(err)
	}

	state := true

	t.Run("OBO_simulado_TLS_rol", func(t *testing.T) {
		result, err := bridge.ChangeRole(
			ctx,
			"public.jwt.signature",
			targetID,
			models.AdminUserRoleRequest{
				IsAdmin: &state,
				Reason:  "Promocion sobre TLS",
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := validateRoleSnapshot(
			result, actorID, targetID,
			true, "Promocion sobre TLS",
		); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("OBO_simulado_TLS_bloqueo", func(t *testing.T) {
		result, err := bridge.ChangeAccess(
			ctx,
			"public.jwt.signature",
			targetID,
			models.AdminUserAccessRequest{
				IsBlocked: &state,
				Reason:    "Bloqueo sobre TLS",
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := validateAccessSnapshot(
			result, actorID, targetID,
			true, "Bloqueo sobre TLS",
		); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("TLS13_y_JWT_invalido", func(t *testing.T) {
		request, err := http.NewRequestWithContext(
			ctx,
			http.MethodPatch,
			server.URL+
				"/internal/sec006/admin/users/"+
				strconv.Itoa(targetID)+"/role",
			strings.NewReader(`{"isAdmin":false,"reason":"Intento TLS invalido"}`),
		)
		if err != nil {
			t.Fatal(err)
		}

		request.Header.Set(
			"Authorization",
			"Bearer invalid.jwt.signature",
		)
		request.Header.Set(
			"Content-Type", "application/json",
		)

		response, err := server.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()

		if response.TLS == nil ||
			response.TLS.Version != tls.VersionTLS13 {
			t.Fatal("TLS 1.3 no negociado")
		}

		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf(
				"JWT invalido: HTTP %d",
				response.StatusCode,
			)
		}
	})

	t.Run("certificado_no_confiable_rechazado", func(t *testing.T) {
		untrusted := &http.Client{
			Transport: &http.Transport{
				Proxy: nil,
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS13,
				},
			},
			Timeout: 3 * time.Second,
		}

		req, err := http.NewRequestWithContext(
			ctx, http.MethodGet, server.URL, nil,
		)
		if err != nil {
			t.Fatal(err)
		}

		response, err := untrusted.Do(req)
		if err == nil {
			response.Body.Close()
			t.Fatal("certificado no confiable aceptado")
		}
	})

	t.Run("persistencia_y_auditoria", func(t *testing.T) {
		var admin, blocked bool

		err := appDB.QueryRowContext(
			ctx,
			`SELECT is_admin, is_blocked
			 FROM public.users WHERE id=$1`,
			targetID,
		).Scan(&admin, &blocked)

		if err != nil || !admin || !blocked {
			t.Fatalf(
				"estados incorrectos: admin=%v blocked=%v err=%v",
				admin, blocked, err,
			)
		}

		for _, table := range []string{
			"public.user_role_audit",
			"public.user_access_audit",
		} {
			var count int

			err := appDB.QueryRowContext(
				ctx,
				"SELECT count(*) FROM "+table+
					" WHERE target_user_id=$1 AND actor_user_id=$2",
				targetID, actorID,
			).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"auditoria %s: count=%d err=%v",
					table, count, err,
				)
			}
		}
	})

	if exchanger.calls != 2 ||
		exchanger.received != "public.jwt.signature" {
		t.Fatal("contrato OBO incorrecto")
	}

	t.Log("SEC-006 S5D4B2F2E2A: TLS POSTGRESQL E2E PASS")
}

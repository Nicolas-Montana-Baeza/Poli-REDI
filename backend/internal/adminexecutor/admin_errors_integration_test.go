//go:build integration

package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/models"
)

const (
	e3b2bTenant   = "a0000000-0000-4000-8000-0000000024a1"
	e3b2bActorOID = "f0000000-0000-4000-8000-0000000024a1"
)

func TestSEC006AdminErrorsPostgresEndToEnd(t *testing.T) {
	for _, name := range []string{
		"POLIREDI_3C_ISOLATED",
		"POLIREDI_SEC006_EPHEMERAL",
		"POLIREDI_SEC006_EXECUTOR_EPHEMERAL",
	} {
		if os.Getenv(name) != "1" {
			t.Fatal("E3B2B requires the isolated ephemeral verifier: " + name)
		}
	}

	appURL := c3cURL(t, "DATABASE_URL", "poliredi_app")
	execURL := c3cURL(t, "SEC006_EXECUTOR_DATABASE_URL", executorLoginRole)
	if appURL.Hostname() != execURL.Hostname() || appURL.Port() != execURL.Port() ||
		appURL.Path != execURL.Path {
		t.Fatal("the public and executor connections do not target the same ephemeral DB")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	appDB, err := sql.Open("pgx", appURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer appDB.Close()
	execDB, err := sql.Open("pgx", execURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer execDB.Close()
	if err := appDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := execDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	lookup := func(email string) int {
		t.Helper()
		var id int
		if err := appDB.QueryRowContext(ctx,
			"SELECT id FROM public.users WHERE email=$1", email).Scan(&id); err != nil || id <= 0 {
			t.Fatalf("missing ephemeral fixture %q: %v", email, err)
		}
		return id
	}
	actor := lookup("sec006-errors-actor@example.invalid")
	target := lookup("sec006-errors-target@example.invalid")
	blocked := lookup("sec006-errors-blocked@example.invalid")
	var missing int
	if err := appDB.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(id),0)+100000 FROM public.users").Scan(&missing); err != nil {
		t.Fatal(err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	issuer := "https://login.microsoftonline.com/" + e3b2bTenant + "/v2.0"
	verifier, err := NewEntraJWTVerifier(e3b2bTenant, issuer, c3cAudience, c3cClient,
		func(*jwt.Token) (any, error) { return &key.PublicKey, nil })
	if err != nil {
		t.Fatal(err)
	}
	directory, err := NewPostgresDirectory(execDB)
	if err != nil {
		t.Fatal(err)
	}
	operator, err := NewPostgresOperator(execDB)
	if err != nil {
		t.Fatal(err)
	}
	service, err := New(e3b2bTenant, verifier, directory, operator)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewUnstartedServer(handler)
	server.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	server.StartTLS()
	defer server.Close()
	client, err := adminbridge.NewPrivateExecutorHTTPClient(server.URL, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}

	token := c3cToken(t, key, e3b2bActorOID)

	identity, verifyErr := verifier.Verify(ctx, token)
	if verifyErr != nil ||
		identity.TenantID != e3b2bTenant ||
		identity.OID != e3b2bActorOID {
		t.Fatalf("JWT de integracion rechazado: %v", verifyErr)
	}

	cases := []struct {
		name, action string
		target       int
		state        bool
		sqlstate     string
		httpStatus   int
		bridgeErr    error
	}{
		{"rol_usuario_inexistente", "role", missing, true, "P0722", 404, adminbridge.ErrNotFound},
		{"rol_sin_cambios", "role", target, false, "P0723", 409, adminbridge.ErrConflict},
		{"acceso_usuario_inexistente", "access", missing, true, "P0732", 404, adminbridge.ErrNotFound},
		{"acceso_sin_cambios", "access", target, false, "P0733", 409, adminbridge.ErrConflict},
		{"promocion_cuenta_bloqueada", "role", blocked, true, "P0724", 409, adminbridge.ErrConflict},
	}
	const reason = "Operacion rechazada de prueba"

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Prove the SQLSTATE came from the real PostgreSQL function.
			tx, err := beginCheckedTransaction(ctx, execDB,
				&sql.TxOptions{Isolation: sql.LevelSerializable})
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err := activateTransactionRole(ctx, tx, executorWriteRole); err != nil {
				t.Fatal(err)
			}
			query := sqlChangeAdminRoleSnapshot
			if tc.action == "access" {
				query = sqlChangeAdminAccessSnapshot
			}
			var snapshot []byte
			err = tx.QueryRowContext(ctx, query, actor, tc.target, tc.state, reason).Scan(&snapshot)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tc.sqlstate {
				t.Fatalf("wanted SQLSTATE %s, got %v", tc.sqlstate, err)
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal(err)
			}

			body := fmt.Sprintf(`{"isAdmin":%t,"reason":%q}`, tc.state, reason)
			if tc.action == "access" {
				body = fmt.Sprintf(`{"isBlocked":%t,"reason":%q}`, tc.state, reason)
			}
			endpoint := fmt.Sprintf("%s/internal/sec006/admin/users/%d/%s",
				server.URL, tc.target, tc.action)
			req, err := http.NewRequestWithContext(ctx, http.MethodPatch,
				endpoint, strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			response, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if response.TLS == nil || response.TLS.Version != tls.VersionTLS13 ||
				response.StatusCode != tc.httpStatus {
				t.Fatalf("got HTTP %d TLS %v; wanted HTTP %d TLS1.3",
					response.StatusCode, response.TLS, tc.httpStatus)
			}

			state := tc.state
			if tc.action == "role" {
				_, err = client.ChangeRole(ctx, token, tc.target,
					models.AdminUserRoleRequest{IsAdmin: &state, Reason: reason})
			} else {
				_, err = client.ChangeAccess(ctx, token, tc.target,
					models.AdminUserAccessRequest{IsBlocked: &state, Reason: reason})
			}
			if !errors.Is(err, tc.bridgeErr) {
				t.Fatalf("wanted bridge error %v; got %v", tc.bridgeErr, err)
			}
		})
	}

	// All operations were rejected: the fixtures must retain their state.
	for _, item := range []struct {
		id      int
		blocked bool
	}{{target, false}, {blocked, true}} {
		var isAdmin, isBlocked bool
		if err := appDB.QueryRowContext(ctx,
			"SELECT is_admin, is_blocked FROM public.users WHERE id=$1",
			item.id).Scan(&isAdmin, &isBlocked); err != nil {
			t.Fatal(err)
		}
		if isAdmin || isBlocked != item.blocked {
			t.Fatalf("rejected operation altered fixture id=%d", item.id)
		}
	}
	if t.Failed() {
		return
	}

	t.Log("SEC-006 S5D4B2F2E3B2B: SQLSTATE HTTPS E2E PASS")
}

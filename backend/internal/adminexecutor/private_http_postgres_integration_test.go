//go:build integration

package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"poli-redi-api/internal/models"
)

const (
	c3cTenant     = "a0000000-0000-4000-8000-0000000024a1"
	c3cActorOID   = "c0000000-0000-4000-8000-0000000024a1"
	c3cBlockedOID = "c0000000-0000-4000-8000-0000000024c1"
	c3cAudience   = "api://d0000000-0000-4000-8000-0000000024a1"
	c3cClient     = "e0000000-0000-4000-8000-0000000024a1"
)

func c3cURL(t *testing.T, name, expectedUser string) *url.URL {
	t.Helper()

	u, err := url.Parse(os.Getenv(name))

	if err != nil ||
		(u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/poliredi" ||
		u.User == nil ||
		u.User.Username() != expectedUser {
		t.Fatalf("%s no es una base efimera autorizada", name)
	}

	return u
}

func c3cToken(
	t *testing.T,
	key *rsa.PrivateKey,
	oid string,
) string {
	t.Helper()

	now := time.Now().UTC()
	issuer := "https://login.microsoftonline.com/" +
		c3cTenant + "/v2.0"

	claims := jwt.MapClaims{
		"iss": issuer,
		"aud": c3cAudience,
		"tid": c3cTenant,
		"oid": oid,
		"azp": c3cClient,
		"scp": "PoliREDI.Admin.Execute",
		"ver": "2.0",
		"sub": "sec006-c3c-test-subject",
		"iat": now.Unix(),
		"nbf": now.Add(-time.Minute).Unix(),
		"exp": now.Add(10 * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodRS256, claims,
	)
	token.Header["kid"] = "sec006-c3c-local-key"

	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}

	return signed
}

func c3cCall(
	t *testing.T,
	ctx context.Context,
	handler http.Handler,
	token string,
	targetID int,
	action, body string,
) (int, []byte) {
	t.Helper()

	path := fmt.Sprintf(
		"/internal/sec006/admin/users/%d/%s",
		targetID, action,
	)

	req := httptest.NewRequest(
		http.MethodPatch,
		path,
		strings.NewReader(body),
	).WithContext(ctx)

	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)

	return response.Code, response.Body.Bytes()
}

func TestSEC006PrivateHTTPPostgresEndToEnd(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_EXECUTOR_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero")
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")

	appURL := c3cURL(t, "DATABASE_URL", "poliredi_app")
	execURL := c3cURL(
		t,
		"SEC006_EXECUTOR_DATABASE_URL",
		executorLoginRole,
	)

	if appURL.Port() != execURL.Port() {
		t.Fatal("las conexiones no apuntan a la misma base efimera")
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

	execDB, err := sql.Open("pgx", execURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer execDB.Close()

	for name, db := range map[string]*sql.DB{
		"app":      appDB,
		"ejecutor": execDB,
	} {
		if err := db.PingContext(ctx); err != nil {
			t.Fatalf("conexion %s: %v", name, err)
		}
	}

	lookup := func(email string) int {
		t.Helper()
		var id int

		err := appDB.QueryRowContext(
			ctx,
			`SELECT id FROM public.users WHERE email = $1`,
			email,
		).Scan(&id)

		if err != nil || id <= 0 {
			t.Fatalf("fixture ausente %s: %v", email, err)
		}
		return id
	}

	actorID := lookup(
		"sec006-private-http-actor@example.invalid",
	)
	targetID := lookup(
		"sec006-private-http-target@example.invalid",
	)
	blockedID := lookup(
		"sec006-private-http-blocked@example.invalid",
	)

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

	directory, err := NewPostgresDirectory(execDB)
	if err != nil {
		t.Fatal(err)
	}

	operator, err := NewPostgresOperator(execDB)
	if err != nil {
		t.Fatal(err)
	}

	service, err := New(
		c3cTenant,
		verifier,
		directory,
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	actorToken := c3cToken(t, key, c3cActorOID)
	blockedToken := c3cToken(t, key, c3cBlockedOID)

	t.Run("JWT_rol_auditoria_HTTP", func(t *testing.T) {
		status, data := c3cCall(
			t, ctx, handler, actorToken,
			targetID, "role",
			`{"isAdmin":true,"reason":"Promocion HTTP atomica"}`,
		)

		if status != http.StatusOK {
			t.Fatalf("HTTP %d: %s", status, string(data))
		}

		var result models.AdminUserRoleResult
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}

		if err := validateRoleSnapshot(
			result, actorID, targetID,
			true, "Promocion HTTP atomica",
		); err != nil {
			t.Fatal(err)
		}

		if result.User.Email !=
			"sec006-private-http-target@example.invalid" ||
			result.Audit.ActorName != "SEC006 Private HTTP Actor" {
			t.Fatal("identidad o nombre de auditoria incorrectos")
		}
	})

	t.Run("JWT_bloqueo_auditoria_HTTP", func(t *testing.T) {
		status, data := c3cCall(
			t, ctx, handler, actorToken,
			targetID, "access",
			`{"isBlocked":true,"reason":"Bloqueo HTTP atomico"}`,
		)

		if status != http.StatusOK {
			t.Fatalf("HTTP %d: %s", status, string(data))
		}

		var result models.AdminUserAccessResult
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}

		if err := validateAccessSnapshot(
			result, actorID, targetID,
			true, "Bloqueo HTTP atomico",
		); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("persistencia_y_auditorias", func(t *testing.T) {
		var admin, blocked bool

		err := appDB.QueryRowContext(
			ctx,
			`SELECT is_admin, is_blocked
			 FROM public.users WHERE id = $1`,
			targetID,
		).Scan(&admin, &blocked)

		if err != nil || !admin || !blocked {
			t.Fatalf(
				"estados no persistidos: %v %v err=%v",
				admin, blocked, err,
			)
		}

		queries := []string{
			`SELECT count(*) FROM public.user_role_audit
			 WHERE target_user_id=$1 AND actor_user_id=$2`,
			`SELECT count(*) FROM public.user_access_audit
			 WHERE target_user_id=$1 AND actor_user_id=$2`,
		}

		for _, query := range queries {
			var count int
			err := appDB.QueryRowContext(
				ctx, query, targetID, actorID,
			).Scan(&count)

			if err != nil || count != 1 {
				t.Fatalf(
					"auditoria incorrecta: count=%d err=%v",
					count, err,
				)
			}
		}
	})

	t.Run("JWT_invalido_rechazado", func(t *testing.T) {
		status, _ := c3cCall(
			t, ctx, handler,
			"invalid.jwt.signature",
			targetID, "role",
			`{"isAdmin":false,"reason":"Intento no autorizado"}`,
		)
		if status != http.StatusUnauthorized {
			t.Fatalf("JWT invalido produjo HTTP %d", status)
		}
	})

	t.Run("administrador_bloqueado_rechazado", func(t *testing.T) {
		status, _ := c3cCall(
			t, ctx, handler,
			blockedToken,
			targetID, "role",
			`{"isAdmin":false,"reason":"Intento no autorizado"}`,
		)
		if status != http.StatusForbidden {
			t.Fatalf("administrador bloqueado: HTTP %d", status)
		}
	})

	t.Run("cambio_propio_rechazado", func(t *testing.T) {
		status, _ := c3cCall(
			t, ctx, handler,
			actorToken,
			actorID, "role",
			`{"isAdmin":false,"reason":"Intento sobre si mismo"}`,
		)
		if status != http.StatusForbidden {
			t.Fatalf("operacion propia: HTTP %d", status)
		}
	})

	t.Run("bloqueado_sigue_sin_operar", func(t *testing.T) {
		var admin, blocked bool

		err := appDB.QueryRowContext(
			ctx,
			`SELECT is_admin, is_blocked
			 FROM public.users WHERE id=$1`,
			blockedID,
		).Scan(&admin, &blocked)

		if err != nil || !admin || !blocked {
			t.Fatal("fixture bloqueado alterado inesperadamente")
		}
	})

	t.Log("SEC-006 S5D4B2F2D2C3C: HTTP POSTGRESQL E2E PASS")
}

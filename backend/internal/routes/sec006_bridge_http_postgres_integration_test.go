//go:build integration

package routes

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/adminexecutor"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
)

const (
	e3c4Tenant      = "a0000000-0000-4000-8000-0000000024a1"
	e3c4OID         = "f0000000-0000-4000-8000-0000000024a1"
	e3c4Audience    = "api://d0000000-0000-4000-8000-0000000024a1"
	e3c4Client      = "e0000000-0000-4000-8000-0000000024a1"
	e3c4PublicToken = "public.jwt.signature"
)

type e3c4OBO struct {
	delegated string
	calls     int
}

func (o *e3c4OBO) Exchange(
	ctx context.Context, assertion string,
) (string, error) {
	if ctx == nil || ctx.Err() != nil ||
		assertion != e3c4PublicToken {
		return "", adminbridge.ErrUnavailable
	}
	o.calls++
	return o.delegated, nil
}

func e3c4DSN(t *testing.T, key, login string) *url.URL {
	t.Helper()

	u, err := url.Parse(os.Getenv(key))
	if err != nil || u == nil || u.User == nil ||
		(u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.User.Username() != login ||
		strings.TrimPrefix(u.Path, "/") != "poliredi" ||
		u.Port() == "" {
		t.Fatalf("conexion efimera invalida: %s", key)
	}

	ip := net.ParseIP(u.Hostname())
	if u.Hostname() != "localhost" &&
		(ip == nil || !ip.IsLoopback()) {
		t.Fatalf("conexion no local: %s", key)
	}
	return u
}

func TestSEC006PublicBridgePostgresHTTPSEndToEnd(t *testing.T) {
	for _, key := range []string{
		"POLIREDI_3C_ISOLATED",
		"POLIREDI_SEC006_EPHEMERAL",
		"POLIREDI_SEC006_EXECUTOR_EPHEMERAL",
	} {
		if os.Getenv(key) != "1" {
			t.Skip("solo PostgreSQL efimero aislado")
		}
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")
	t.Setenv("MVP_SCOPE", "mvp3")

	publicURL := e3c4DSN(t, "DATABASE_URL", "poliredi_app")
	executorURL := e3c4DSN(
		t, "SEC006_EXECUTOR_DATABASE_URL",
		"poliredi_admin_executor_login",
	)
	if publicURL.Host != executorURL.Host {
		t.Fatal("conexiones PostgreSQL no coinciden")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	appDB, err := sql.Open("pgx", publicURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer appDB.Close()

	execDB, err := sql.Open("pgx", executorURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer execDB.Close()

	if err := database.CheckSEC006BridgeStartup(ctx, appDB); err != nil {
		t.Fatalf("conexion publica no preparada: %v", err)
	}
	if err := execDB.PingContext(ctx); err != nil {
		t.Fatal("ejecutor PostgreSQL no disponible")
	}

	lookup := func(email string) int {
		t.Helper()
		var id int
		err := appDB.QueryRowContext(
			ctx, "SELECT id FROM public.users WHERE email=$1", email,
		).Scan(&id)
		if err != nil || id <= 0 {
			t.Fatalf("fixture ausente %q: %v", email, err)
		}
		return id
	}

	actorID := lookup("sec006-errors-actor@example.invalid")
	targetID := lookup("sec006-errors-target@example.invalid")

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	issuer := "https://login.microsoftonline.com/" +
		e3c4Tenant + "/v2.0"

	verifier, err := adminexecutor.NewEntraJWTVerifier(
		e3c4Tenant, issuer, e3c4Audience, e3c4Client,
		func(*jwt.Token) (any, error) {
			return &key.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	directory, err := adminexecutor.NewPostgresDirectory(execDB)
	if err != nil {
		t.Fatal(err)
	}
	operator, err := adminexecutor.NewPostgresOperator(execDB)
	if err != nil {
		t.Fatal(err)
	}
	service, err := adminexecutor.New(
		e3c4Tenant, verifier, directory, operator,
	)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := adminexecutor.NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	claims := jwt.MapClaims{
		"iss": issuer,
		"aud": e3c4Audience,
		"tid": e3c4Tenant,
		"oid": e3c4OID,
		"azp": e3c4Client,
		"scp": "PoliREDI.Admin.Execute",
		"ver": "2.0",
		"sub": "sec006-e3c4-test-subject",
		"iat": time.Now().Unix(),
		"nbf": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
	}
	jwtB := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	jwtB.Header["kid"] = "sec006-e3c4-test-key"

	delegatedToken, err := jwtB.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.Verify(ctx, delegatedToken); err != nil {
		t.Fatalf("JWT delegado rechazado: %v", err)
	}

	private := httptest.NewUnstartedServer(handler)
	private.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	private.StartTLS()
	defer private.Close()

	client, err := adminbridge.NewPrivateExecutorHTTPClient(
		private.URL, private.Client().Transport,
	)
	if err != nil {
		t.Fatal(err)
	}

	exchanger := &e3c4OBO{delegated: delegatedToken}
	bridge, err := adminbridge.New(exchanger, client)
	if err != nil {
		t.Fatal(err)
	}

	// Solo la autenticacion de entrada se inyecta como fixture.
	// Los handlers, OBO simulado, HTTPS, JWT del ejecutor
	// y PostgreSQL son componentes reales.
	api := fiber.New()
	testAuth := func(c *fiber.Ctx) error {
		c.Locals("localUser", models.LocalAuthUser{
			ID: actorID, IsAdmin: true,
		})
		return c.Next()
	}
	registerRoutesWithSEC006Bridge(api, testAuth, bridge)

	patch := func(
		target int, action, payload, token string,
	) (int, []byte) {
		t.Helper()

		path := fmt.Sprintf(
			"http://example.invalid/api/admin/users/%d/%s",
			target, action,
		)
		req, err := http.NewRequest(
			http.MethodPatch, path, strings.NewReader(payload),
		)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		response, err := api.Test(req, 10000)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()

		body, err := io.ReadAll(io.LimitReader(
			response.Body, 65537,
		))
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, body
	}

	roleJSON := `{"isAdmin":true,"reason":"Promocion SEC006 E3B3C4"}`
	accessJSON := `{"isBlocked":true,"reason":"Bloqueo SEC006 E3B3C4"}`

	status, body := patch(
		targetID, "role", roleJSON, e3c4PublicToken,
	)
	if status != http.StatusOK {
		t.Fatalf("cambio rol HTTP %d: %s", status, body)
	}

	var roleResult models.AdminUserRoleResult
	if err := json.Unmarshal(body, &roleResult); err != nil {
		t.Fatal(err)
	}
	if roleResult.User.ID != targetID ||
		!roleResult.User.IsAdmin ||
		roleResult.Audit.ID <= 0 ||
		roleResult.Audit.ActorUserID != actorID {
		t.Fatal("resultado de rol o auditoria inconsistente")
	}

	status, body = patch(
		targetID, "access", accessJSON, e3c4PublicToken,
	)
	if status != http.StatusOK {
		t.Fatalf("cambio acceso HTTP %d: %s", status, body)
	}

	var accessResult models.AdminUserAccessResult
	if err := json.Unmarshal(body, &accessResult); err != nil {
		t.Fatal(err)
	}
	if accessResult.User.ID != targetID ||
		!accessResult.User.IsBlocked ||
		accessResult.Audit.ID <= 0 ||
		accessResult.Audit.ActorUserID != actorID {
		t.Fatal("resultado de acceso o auditoria inconsistente")
	}

	for _, tc := range []struct {
		name                   string
		target                 int
		action, payload, token string
		expected               int
	}{
		{"rol_sin_cambios", targetID, "role",
			roleJSON, e3c4PublicToken, 409},
		{"acceso_sin_cambios", targetID, "access",
			accessJSON, e3c4PublicToken, 409},
		{"usuario_inexistente", targetID + 100000,
			"role", roleJSON, e3c4PublicToken, 404},
		{"sin_bearer", targetID, "role",
			roleJSON, "", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, _ := patch(
				tc.target, tc.action,
				tc.payload, tc.token,
			)
			if status != tc.expected {
				t.Fatalf(
					"HTTP %d, esperado %d",
					status, tc.expected,
				)
			}
		})
	}

	var admin, blocked bool
	if err := appDB.QueryRowContext(
		ctx,
		"SELECT is_admin, is_blocked FROM public.users WHERE id=$1",
		targetID,
	).Scan(&admin, &blocked); err != nil {
		t.Fatal(err)
	}
	if !admin || !blocked || exchanger.calls != 5 {
		t.Fatalf(
			"estado u OBO incorrecto: admin=%t blocked=%t calls=%d",
			admin, blocked, exchanger.calls,
		)
	}

	if t.Failed() {
		return
	}
	t.Log("SEC-006 S5D4B2F2E3B3C4: PUBLIC BRIDGE HTTPS E2E PASS")
}

package adminexecutor

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func privateHTTPFixture(
	t *testing.T,
	blocked bool,
	malformedSnapshot bool,
) (http.Handler, string) {
	t.Helper()
	t.Setenv("DEV_AUTH_ENABLED", "false")

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewEntraJWTVerifier(
		testTenant, testIssuer, testAudience,
		testAuthorizedClientID,
		func(token *jwt.Token) (any, error) {
			return &key.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	user := validUser()
	user.IsBlocked = blocked

	service, err := New(
		testTenant,
		verifier,
		fakeDirectory{user: user},
		&d2c3Operator{malformed: malformedSnapshot},
	)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	token := signTestEntraToken(
		t, key, jwt.SigningMethodRS256,
		validEntraClaims(), true,
	)

	return handler, token
}

func TestPrivateHTTPAuthorizedOperations(t *testing.T) {
	handler, token := privateHTTPFixture(
		t, false, false,
	)

	cases := []struct {
		name string
		path string
		body string
	}{
		{
			name: "cambiar_rol",
			path: "/internal/sec006/admin/users/9/role",
			body: `{"isAdmin":true,"reason":"Cambio autorizado"}`,
		},
		{
			name: "cambiar_bloqueo",
			path: "/internal/sec006/admin/users/9/access",
			body: `{"isBlocked":true,"reason":"Bloqueo autorizado"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPatch,
				tc.path,
				strings.NewReader(tc.body),
			)
			request.Header.Set(
				"Authorization", "Bearer "+token,
			)
			request.Header.Set(
				"Content-Type", "application/json",
			)

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf(
					"esperado 200, recibido %d: %s",
					response.Code, response.Body.String(),
				)
			}

			if response.Header().Get(
				"Cache-Control",
			) != "no-store" {
				t.Fatal("respuesta administrativa cacheable")
			}
		})
	}
}

func TestPrivateHTTPDenials(t *testing.T) {
	handler, token := privateHTTPFixture(
		t, false, false,
	)
	blockedHandler, blockedToken := privateHTTPFixture(
		t, true, false,
	)
	badReaderHandler, badReaderToken := privateHTTPFixture(
		t, false, true,
	)

	cases := []struct {
		name    string
		handler http.Handler
		method  string
		path    string
		token   string
		body    string
		status  int
	}{
		{
			name:    "sin_token",
			handler: handler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			body:    `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status:  401,
		},
		{
			name:    "JWT_invalido",
			handler: handler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			token:   "invalid.jwt.signature",
			body:    `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status:  401,
		},
		{
			name:    "administrador_bloqueado",
			handler: blockedHandler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			token:   blockedToken,
			body:    `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status:  403,
		},
		{
			name:    "actor_suplantado",
			handler: handler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			token:   token,
			body:    `{"isAdmin":true,"reason":"Cambio autorizado","actorID":7}`,
			status:  400,
		},
		{
			name:    "estado_ausente",
			handler: handler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			token:   token,
			body:    `{"reason":"Cambio autorizado"}`,
			status:  400,
		},
		{
			name:    "snapshot_auditoria_invalida",
			handler: badReaderHandler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/role",
			token:   badReaderToken,
			body:    `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status:  503,
		},
		{
			name:    "ruta_desconocida",
			handler: handler,
			method:  "PATCH",
			path:    "/internal/sec006/admin/users/9/identity",
			token:   token,
			body:    `{}`,
			status:  404,
		},
		{
			name:    "metodo_incorrecto",
			handler: handler,
			method:  "GET",
			path:    "/internal/sec006/admin/users/9/role",
			token:   token,
			status:  405,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(
				tc.method, tc.path,
				strings.NewReader(tc.body),
			)
			if tc.token != "" {
				request.Header.Set(
					"Authorization",
					"Bearer "+tc.token,
				)
			}
			request.Header.Set(
				"Content-Type", "application/json",
			)

			response := httptest.NewRecorder()
			tc.handler.ServeHTTP(response, request)

			if response.Code != tc.status {
				t.Fatalf(
					"esperado %d, recibido %d: %s",
					tc.status,
					response.Code,
					response.Body.String(),
				)
			}
		})
	}
}

func TestPrivateHTTPRejectsLegacyOperator(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	legacy := &d2c3LegacyOnly{}
	service := d2c3Service(
		t, d2c3Directory{}, legacy,
	)

	_, err := NewPrivateAdminHTTPHandler(service)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("operador antiguo aceptado: %v", err)
	}

	if legacy.calls != 0 {
		t.Fatal("se ejecuto el operador antiguo")
	}
}

func TestPrivateHTTPUsesOnlyAtomicSnapshots(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &d2c3Operator{}
	service := d2c3Service(
		t, d2c3Directory{}, operator,
	)

	handler, err := NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		path string
		body string
	}{
		{
			name: "rol",
			path: "/internal/sec006/admin/users/9/role",
			body: `{"isAdmin":true,"reason":"Promocion autorizada"}`,
		},
		{
			name: "acceso",
			path: "/internal/sec006/admin/users/9/access",
			body: `{"isBlocked":true,"reason":"Bloqueo autorizado"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPatch,
				tc.path,
				strings.NewReader(tc.body),
			)
			req.Header.Set("Authorization", "Bearer token-B")
			req.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)

			if response.Code != http.StatusOK {
				t.Fatalf(
					"respuesta %d: %s",
					response.Code,
					response.Body.String(),
				)
			}
		})
	}

	if operator.roleCalls != 1 ||
		operator.accessCalls != 1 ||
		operator.legacyCalls != 0 {
		t.Fatalf(
			"operaciones inesperadas: rol=%d acceso=%d legacy=%d",
			operator.roleCalls,
			operator.accessCalls,
			operator.legacyCalls,
		)
	}
}

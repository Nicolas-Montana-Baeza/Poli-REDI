package routes

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/handlers"
	"poli-redi-api/internal/models"
)

type e3b3RouteBridge struct {
	roleCalls, accessCalls int
	lastToken              string
	lastTarget             int
	roleError, accessError error
}

var _ handlers.SEC006AdminBridge = (*e3b3RouteBridge)(nil)

func (b *e3b3RouteBridge) ChangeRole(
	_ context.Context, token string, target int, req models.AdminUserRoleRequest,
) (models.AdminUserRoleResult, error) {
	b.roleCalls++
	b.lastToken, b.lastTarget = token, target
	if b.roleError != nil {
		return models.AdminUserRoleResult{}, b.roleError
	}
	return models.AdminUserRoleResult{
		User: models.LocalAuthUser{ID: target, IsAdmin: *req.IsAdmin},
		Audit: models.UserRoleAudit{
			ID: 101, TargetUserID: target, ActorUserID: 7,
			PreviousIsAdmin: !*req.IsAdmin, NewIsAdmin: *req.IsAdmin,
			Reason: req.Reason, ChangedAt: time.Now().UTC(),
		},
	}, nil
}

func (b *e3b3RouteBridge) ChangeAccess(
	_ context.Context, token string, target int, req models.AdminUserAccessRequest,
) (models.AdminUserAccessResult, error) {
	b.accessCalls++
	b.lastToken, b.lastTarget = token, target
	if b.accessError != nil {
		return models.AdminUserAccessResult{}, b.accessError
	}
	return models.AdminUserAccessResult{
		User: models.LocalAuthUser{ID: target, IsBlocked: *req.IsBlocked},
		Audit: models.UserAccessAudit{
			ID: 102, TargetUserID: target, ActorUserID: 7,
			PreviousIsBlocked: !*req.IsBlocked, NewIsBlocked: *req.IsBlocked,
			Reason: req.Reason, ChangedAt: time.Now().UTC(),
		},
	}, nil
}

func e3b3NewRoutesApp(t *testing.T, scope string, actor *models.LocalAuthUser, bridge handlers.SEC006AdminBridge) *fiber.App {
	t.Helper()
	t.Setenv("MVP_SCOPE", scope)
	t.Setenv("DEV_AUTH_ENABLED", "false")
	app := fiber.New()
	// Simula únicamente RequireAuth; RequireAdmin y las rutas son los reales.
	authMiddleware := func(c *fiber.Ctx) error {
		if actor != nil {
			c.Locals("localUser", *actor)
		}
		return c.Next()
	}
	registerRoutesWithSEC006Bridge(app, authMiddleware, bridge)
	return app
}

func e3b3Request(t *testing.T, app *fiber.App, path, body, authorization string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, "http://example.invalid"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	response, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestSEC006SecureRoutesDelegateToBridge(t *testing.T) {
	for _, scope := range []string{"mvp3", "full"} {
		t.Run(scope, func(t *testing.T) {
			bridge := &e3b3RouteBridge{}
			actor := &models.LocalAuthUser{ID: 7, IsAdmin: true}
			app := e3b3NewRoutesApp(t, scope, actor, bridge)
			token := "Bearer public.jwt.signature"
			for _, tc := range []struct{ action, body string }{
				{"role", `{"isAdmin":true,"reason":"Cambio autorizado"}`},
				{"access", `{"isBlocked":true,"reason":"Bloqueo autorizado"}`},
			} {
				got := e3b3Request(t, app, "/api/admin/users/9/"+tc.action, tc.body, token)
				if got != http.StatusOK {
					t.Fatalf("%s: HTTP %d; esperado 200", tc.action, got)
				}
			}
			if bridge.roleCalls != 1 || bridge.accessCalls != 1 ||
				bridge.lastToken != "public.jwt.signature" || bridge.lastTarget != 9 {
				t.Fatalf("rutas no delegaron al bridge: %+v", bridge)
			}
		})
	}
}

func TestSEC006SecureRoutesFailClosed(t *testing.T) {
	admin := &models.LocalAuthUser{ID: 7, IsAdmin: true}
	cases := []struct {
		name          string
		actor         *models.LocalAuthUser
		bridgePresent bool
		path          string
		authorization string
		expected      int
	}{
		{"sin_identidad", nil, true, "/api/admin/users/9/role", "Bearer public.jwt.signature", 401},
		{"no_administrador", &models.LocalAuthUser{ID: 7}, true, "/api/admin/users/9/role", "Bearer public.jwt.signature", 403},
		{"administrador_bloqueado", &models.LocalAuthUser{ID: 7, IsAdmin: true, IsBlocked: true}, true, "/api/admin/users/9/access", "Bearer public.jwt.signature", 403},
		{"mutacion_propia", &models.LocalAuthUser{ID: 9, IsAdmin: true}, true, "/api/admin/users/9/access", "Bearer public.jwt.signature", 403},
		{"sin_bearer", admin, true, "/api/admin/users/9/role", "", 401},
		{"bridge_nil_rol", admin, false, "/api/admin/users/9/role", "Bearer public.jwt.signature", 503},
		{"bridge_nil_acceso", admin, false, "/api/admin/users/9/access", "Bearer public.jwt.signature", 503},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bridge := &e3b3RouteBridge{}
			var selected handlers.SEC006AdminBridge
			if tc.bridgePresent {
				selected = bridge
			}
			app := e3b3NewRoutesApp(t, "mvp3", tc.actor, selected)
			got := e3b3Request(t, app, tc.path,
				`{"isAdmin":true,"isBlocked":true,"reason":"Operacion autorizada"}`,
				tc.authorization)
			if got != tc.expected {
				t.Fatalf("HTTP %d, esperado %d", got, tc.expected)
			}
			if bridge.roleCalls != 0 || bridge.accessCalls != 0 {
				t.Fatalf("mutacion rechazada alcanzo el bridge: %+v", bridge)
			}
		})
	}
}

func TestSEC006SecureRoutesPreserveBusinessErrors(t *testing.T) {
	for _, tc := range []struct {
		name, action, body string
		bridgeError        error
		expected           int
	}{
		{"rol_404", "role", `{"isAdmin":true,"reason":"Cambio autorizado"}`, adminbridge.ErrNotFound, 404},
		{"rol_409", "role", `{"isAdmin":true,"reason":"Cambio autorizado"}`, adminbridge.ErrConflict, 409},
		{"acceso_404", "access", `{"isBlocked":true,"reason":"Bloqueo autorizado"}`, adminbridge.ErrNotFound, 404},
		{"acceso_409", "access", `{"isBlocked":true,"reason":"Bloqueo autorizado"}`, adminbridge.ErrConflict, 409},
		{"servicio_caido", "role", `{"isAdmin":true,"reason":"Cambio autorizado"}`, adminbridge.ErrUnavailable, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bridge := &e3b3RouteBridge{roleError: tc.bridgeError, accessError: tc.bridgeError}
			actor := &models.LocalAuthUser{ID: 7, IsAdmin: true}
			app := e3b3NewRoutesApp(t, "mvp3", actor, bridge)
			got := e3b3Request(t, app, "/api/admin/users/9/"+tc.action, tc.body, "Bearer public.jwt.signature")
			if got != tc.expected {
				t.Fatalf("HTTP %d, esperado %d", got, tc.expected)
			}
			if bridge.roleCalls+bridge.accessCalls != 1 {
				t.Fatalf("operacion no delegada exactamente una vez: %+v", bridge)
			}
		})
	}
}

func TestSEC006SecureRoutesKeepScopeBoundary(t *testing.T) {
	actor := &models.LocalAuthUser{ID: 7, IsAdmin: true}
	for _, scope := range []string{"mvp1", "mvp2"} {
		t.Run(scope, func(t *testing.T) {
			bridge := &e3b3RouteBridge{}
			app := e3b3NewRoutesApp(t, scope, actor, bridge)
			got := e3b3Request(t, app, "/api/admin/users/9/role",
				`{"isAdmin":true,"reason":"Cambio autorizado"}`, "Bearer public.jwt.signature")
			if got != http.StatusNotFound {
				t.Fatalf("scope %s expuso PATCH: HTTP %d", scope, got)
			}
			if bridge.roleCalls != 0 {
				t.Fatal("bridge invocado fuera de scope")
			}
		})
	}
}

func TestSEC006SecureRoutesPublicRegistration(t *testing.T) {
	t.Setenv("MVP_SCOPE", "mvp3")
	// Solo enumeramos rutas: no se ejecuta ninguna autenticacion.
	// El modo DEV se limita a esta prueba mediante t.Setenv.
	t.Setenv("DEV_AUTH_ENABLED", "true")
	app := fiber.New()
	RegisterRoutesWithSEC006Bridge(app, nil)
	counts := map[string]int{}
	for _, route := range app.GetRoutes(true) {
		if route.Method == http.MethodPatch {
			counts[route.Path]++
		}
	}
	for _, path := range []string{
		"/api/admin/users/:id/role",
		"/api/admin/users/:id/access",
	} {
		if counts[path] != 1 {
			t.Fatalf("registro inseguro o duplicado %s: %d", path, counts[path])
		}
	}
}

func TestSEC006SecureRoutesProductionAuthFailsClosedWithoutConfig(
	t *testing.T,
) {
	t.Setenv("MVP_SCOPE", "mvp3")
	t.Setenv("DEV_AUTH_ENABLED", "false")
	t.Setenv("ENTRA_TENANT_ID", "")
	t.Setenv("ENTRA_API_CLIENT_ID", "")
	t.Setenv("ENTRA_ISSUER", "")

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal(
				"el registro publico acepto configuracion Entra incompleta",
			)
		}
	}()

	RegisterRoutesWithSEC006Bridge(fiber.New(), nil)
}

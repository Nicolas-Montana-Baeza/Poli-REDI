package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/models"
)

type sec006HandlerBridgeStub struct {
	roleCalls   int
	accessCalls int
	lastToken   string
	lastTarget  int
	returnError error
}

func (b *sec006HandlerBridgeStub) ChangeRole(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminUserRoleRequest,
) (models.AdminUserRoleResult, error) {
	b.roleCalls++
	b.lastToken = token
	b.lastTarget = targetID

	if b.returnError != nil {
		return models.AdminUserRoleResult{}, b.returnError
	}

	return models.AdminUserRoleResult{
		User: models.LocalAuthUser{
			ID:      targetID,
			IsAdmin: *request.IsAdmin,
		},
		Audit: models.UserRoleAudit{
			ID:           401,
			TargetUserID: targetID,
			ActorUserID:  7,
			NewIsAdmin:   *request.IsAdmin,
		},
	}, nil
}

func (b *sec006HandlerBridgeStub) ChangeAccess(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminUserAccessRequest,
) (models.AdminUserAccessResult, error) {
	b.accessCalls++
	b.lastToken = token
	b.lastTarget = targetID

	if b.returnError != nil {
		return models.AdminUserAccessResult{}, b.returnError
	}

	return models.AdminUserAccessResult{
		User: models.LocalAuthUser{
			ID:        targetID,
			IsBlocked: *request.IsBlocked,
		},
		Audit: models.UserAccessAudit{
			ID:           402,
			TargetUserID: targetID,
			ActorUserID:  7,
			NewIsBlocked: *request.IsBlocked,
		},
	}, nil
}

func sec006HandlerApp(
	actor *models.LocalAuthUser,
	bridge SEC006AdminBridge,
) *fiber.App {
	app := fiber.New()

	app.Use(func(c *fiber.Ctx) error {
		if actor != nil {
			c.Locals("localUser", *actor)
		}
		return c.Next()
	})

	app.Patch(
		"/admin/users/:id/role",
		SEC006RoleViaBridge(bridge),
	)
	app.Patch(
		"/admin/users/:id/access",
		SEC006AccessViaBridge(bridge),
	)

	return app
}

func sec006HandlerRequest(
	t *testing.T,
	app *fiber.App,
	action string,
	authorization string,
	body string,
) int {
	t.Helper()

	req, err := http.NewRequest(
		http.MethodPatch,
		"http://example.invalid/admin/users/9/"+action,
		strings.NewReader(body),
	)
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

func TestSEC006BridgeHandlersAuthorized(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	actor := &models.LocalAuthUser{
		ID: 7, IsAdmin: true,
	}

	bridge := &sec006HandlerBridgeStub{}
	app := sec006HandlerApp(actor, bridge)

	token := "Bearer public.jwt.signature"

	status := sec006HandlerRequest(
		t, app, "role", token,
		`{"isAdmin":true,"reason":"Promocion autorizada"}`,
	)
	if status != 200 {
		t.Fatalf("rol: HTTP %d", status)
	}

	status = sec006HandlerRequest(
		t, app, "access", token,
		`{"isBlocked":true,"reason":"Bloqueo autorizado"}`,
	)
	if status != 200 {
		t.Fatalf("acceso: HTTP %d", status)
	}

	if bridge.roleCalls != 1 ||
		bridge.accessCalls != 1 ||
		bridge.lastToken != "public.jwt.signature" ||
		bridge.lastTarget != 9 {
		t.Fatal("contrato de bridge incorrecto")
	}
}

func TestSEC006BridgeHandlersRejectUnsafeRequests(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	cases := []struct {
		name   string
		actor  *models.LocalAuthUser
		bridge SEC006AdminBridge
		token  string
		body   string
		status int
	}{
		{
			name:   "sin_autenticacion",
			bridge: &sec006HandlerBridgeStub{},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 401,
		},
		{
			name:   "no_administrador",
			actor:  &models.LocalAuthUser{ID: 7},
			bridge: &sec006HandlerBridgeStub{},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 403,
		},
		{
			name: "administrador_bloqueado",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true, IsBlocked: true,
			},
			bridge: &sec006HandlerBridgeStub{},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 403,
		},
		{
			name: "sin_bearer",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true,
			},
			bridge: &sec006HandlerBridgeStub{},
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 401,
		},
		{
			name: "actor_suplantado_en_JSON",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true,
			},
			bridge: &sec006HandlerBridgeStub{},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado","actorID":7}`,
			status: 400,
		},
		{
			name: "bridge_no_configurado",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true,
			},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 503,
		},
		{
			name: "ejecutor_no_disponible",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true,
			},
			bridge: &sec006HandlerBridgeStub{
				returnError: adminbridge.ErrUnavailable,
			},
			token:  "Bearer public.jwt.signature",
			body:   `{"isAdmin":true,"reason":"Cambio autorizado"}`,
			status: 503,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := sec006HandlerApp(
				tc.actor, tc.bridge,
			)

			status := sec006HandlerRequest(
				t, app, "role",
				tc.token, tc.body,
			)

			if status != tc.status {
				t.Fatalf(
					"esperado HTTP %d, recibido %d",
					tc.status, status,
				)
			}
		})
	}
}

func TestSEC006BridgeHandlersRejectSelf(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	actor := &models.LocalAuthUser{
		ID: 9, IsAdmin: true,
	}
	bridge := &sec006HandlerBridgeStub{}
	app := sec006HandlerApp(actor, bridge)

	status := sec006HandlerRequest(
		t, app, "role",
		"Bearer public.jwt.signature",
		`{"isAdmin":false,"reason":"Intento propio"}`,
	)

	if status != 403 || bridge.roleCalls != 0 {
		t.Fatalf("operacion propia: HTTP %d", status)
	}
}

func TestSEC006BridgeHandlersRejectDevAuth(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "true")

	actor := &models.LocalAuthUser{
		ID: 7, IsAdmin: true,
	}
	bridge := &sec006HandlerBridgeStub{}
	app := sec006HandlerApp(actor, bridge)

	status := sec006HandlerRequest(
		t, app, "role",
		"Bearer public.jwt.signature",
		`{"isAdmin":true,"reason":"Cambio autorizado"}`,
	)

	if status != 403 || bridge.roleCalls != 0 {
		t.Fatalf("DEV auth aceptado: HTTP %d", status)
	}
}

func TestSEC006BridgeHandlersMapsErrors(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	cases := []struct {
		err    error
		status int
	}{
		{adminbridge.ErrUnauthenticated, 401},
		{adminbridge.ErrForbidden, 403},
		{adminbridge.ErrInvalidRequest, 400},
		{adminbridge.ErrUnavailable, 503},
		{errors.New("error interno privado"), 503},
	}

	for _, tc := range cases {
		actor := &models.LocalAuthUser{
			ID: 7, IsAdmin: true,
		}

		app := sec006HandlerApp(
			actor,
			&sec006HandlerBridgeStub{
				returnError: tc.err,
			},
		)

		status := sec006HandlerRequest(
			t, app, "access",
			"Bearer public.jwt.signature",
			`{"isBlocked":true,"reason":"Bloqueo autorizado"}`,
		)

		if status != tc.status {
			t.Fatalf(
				"error %v: HTTP %d, esperado %d",
				tc.err, status, tc.status,
			)
		}
	}
}

func TestSEC006BridgePreludeNeverCallsBridge(t *testing.T) {
	admin := &models.LocalAuthUser{
		ID: 7, IsAdmin: true,
	}

	cases := []struct {
		name           string
		actor          *models.LocalAuthUser
		target         string
		authorization  string
		devAuth        string
		expectedStatus int
	}{
		{
			name:           "sin_usuario",
			target:         "9",
			authorization:  "Bearer public.jwt.signature",
			expectedStatus: 401,
		},
		{
			name:           "no_administrador",
			actor:          &models.LocalAuthUser{ID: 7},
			target:         "9",
			authorization:  "Bearer public.jwt.signature",
			expectedStatus: 403,
		},
		{
			name: "administrador_bloqueado",
			actor: &models.LocalAuthUser{
				ID: 7, IsAdmin: true, IsBlocked: true,
			},
			target:         "9",
			authorization:  "Bearer public.jwt.signature",
			expectedStatus: 403,
		},
		{
			name: "operacion_propia",
			actor: &models.LocalAuthUser{
				ID: 9, IsAdmin: true,
			},
			target:         "9",
			authorization:  "Bearer public.jwt.signature",
			expectedStatus: 403,
		},
		{
			name:           "autenticacion_desarrollo",
			actor:          admin,
			target:         "9",
			authorization:  "Bearer public.jwt.signature",
			devAuth:        "true",
			expectedStatus: 403,
		},
		{
			name:           "token_ausente",
			actor:          admin,
			target:         "9",
			expectedStatus: 401,
		},
		{
			name:           "identificador_invalido",
			actor:          admin,
			target:         "abc",
			authorization:  "Bearer public.jwt.signature",
			expectedStatus: 404,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DEV_AUTH_ENABLED", tc.devAuth)

			bridge := &sec006HandlerBridgeStub{}
			app := sec006HandlerApp(tc.actor, bridge)

			req, err := http.NewRequest(
				http.MethodPatch,
				"http://example.invalid/admin/users/"+
					tc.target+"/role",
				strings.NewReader(
					`{"isAdmin":true,"reason":"Cambio autorizado"}`,
				),
			)
			if err != nil {
				t.Fatal(err)
			}

			req.Header.Set("Content-Type", "application/json")

			if tc.authorization != "" {
				req.Header.Set(
					"Authorization", tc.authorization,
				)
			}

			response, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()

			if response.StatusCode != tc.expectedStatus {
				t.Fatalf(
					"HTTP %d, esperado %d",
					response.StatusCode,
					tc.expectedStatus,
				)
			}

			if bridge.roleCalls != 0 ||
				bridge.accessCalls != 0 {
				t.Fatalf(
					"rechazo continuo hacia el bridge: "+
						"role=%d access=%d",
					bridge.roleCalls,
					bridge.accessCalls,
				)
			}
		})
	}
}

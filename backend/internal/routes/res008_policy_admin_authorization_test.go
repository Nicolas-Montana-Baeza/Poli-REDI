package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"poli-redi-api/internal/models"

	"github.com/gofiber/fiber/v2"
)

func TestRES008PolicyAdminAuthorizationHTTP(t *testing.T) {
	t.Setenv("MVP_SCOPE", "full")
	t.Setenv("DEV_AUTH_ENABLED", "true")

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/admin/reservation-policies"},
		{http.MethodPost, "/api/admin/reservation-policies"},
	}

	scenarios := []struct {
		name   string
		mount  func(*fiber.App)
		status int
	}{
		{
			name:   "sin_autenticacion",
			mount:  RegisterRoutes,
			status: fiber.StatusUnauthorized,
		},
		{
			name: "usuario_normal",
			mount: func(app *fiber.App) {
				registerRoutes(app, func(c *fiber.Ctx) error {
					c.Locals("localUser", models.LocalAuthUser{
						ID:      1,
						IsAdmin: false,
					})
					return c.Next()
				})
			},
			status: fiber.StatusForbidden,
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			for _, endpoint := range endpoints {
				t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
					app := fiber.New()
					scenario.mount(app)

					// El cuerpo intenta suministrar valores de
					// política. La autorización debe rechazar
					// la solicitud ANTES de procesarlos.
					body := strings.NewReader(`{
                        "confirmationDeadlineMinutes": 5,
                        "groupResources": []
                    }`)

					request := httptest.NewRequest(
						endpoint.method,
						endpoint.path,
						body,
					)
					request.Header.Set(
						"Content-Type",
						"application/json",
					)

					response, err := app.Test(request)
					if err != nil {
						t.Fatalf("solicitud HTTP: %v", err)
					}
					defer response.Body.Close()

					if response.StatusCode != scenario.status {
						t.Fatalf(
							"%s %s: HTTP %d, esperado %d",
							endpoint.method,
							endpoint.path,
							response.StatusCode,
							scenario.status,
						)
					}
				})
			}
		})
	}

	t.Log(
		"RES008-16-PASS: usuario normal no puede " +
			"consultar ni publicar politicas administrativas",
	)
}

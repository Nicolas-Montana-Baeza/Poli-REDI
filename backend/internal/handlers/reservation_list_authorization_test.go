package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"poli-redi-api/internal/middleware"
	"poli-redi-api/internal/models"

	"github.com/gofiber/fiber/v2"
)

// Verifica el middleware administrativo real combinado
// con el handler API-002. No monta autenticacion Entra.
func TestAPI002ReservationAdminAuthorizationHTTP(t *testing.T) {
	cases := []struct {
		name        string
		hasIdentity bool
		isAdmin     bool
		wantStatus  int
	}{
		{
			name:       "sin identidad",
			wantStatus: fiber.StatusUnauthorized,
		},
		{
			name:        "usuario normal",
			hasIdentity: true,
			wantStatus:  fiber.StatusForbidden,
		},
		{
			name:        "administrador llega al handler",
			hasIdentity: true,
			isAdmin:     true,
			wantStatus:  fiber.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()

			// Unicamente inyecta la identidad de prueba.
			// RequireAdmin es el middleware de produccion.
			injectIdentity := func(c *fiber.Ctx) error {
				if tc.hasIdentity {
					c.Locals(
						"localUser",
						models.LocalAuthUser{
							ID:      42,
							IsAdmin: tc.isAdmin,
						},
					)
				}
				return c.Next()
			}

			app.Get(
				"/api/reservations",
				injectIdentity,
				middleware.RequireAdmin(),
				GetReservations,
			)

			// El filtro invalido evita acceder a PostgreSQL
			// cuando el administrador llega al handler.
			req := httptest.NewRequest(
				http.MethodGet,
				"/api/reservations?status=INVALID",
				nil,
			)

			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf(
					"estado HTTP: obtenido %d, esperado %d",
					resp.StatusCode,
					tc.wantStatus,
				)
			}
		})
	}
}

func TestAPI002TerminalReservationStatuses(t *testing.T) {
	for _, status := range []string{
		models.ReservationStatusRejected,
		models.ReservationStatusExpired,
	} {
		t.Run(status, func(t *testing.T) {
			filters, err := parseReservationListFilters(
				"",
				"",
				"",
				strings.ToLower(status),
			)
			if err != nil {
				t.Fatalf(
					"estado %s rechazado: %v",
					status,
					err,
				)
			}

			if filters.Status != status {
				t.Fatalf(
					"estado obtenido %q, esperado %q",
					filters.Status,
					status,
				)
			}
		})
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/models"
)

func TestRES012AuthenticatedPayloadRejectsForgedFields(t *testing.T) {
	cases := []struct {
		name  string
		extra string
	}{
		{
			name:  "usuario_ajeno",
			extra: `"userId": 999999`,
		},
		{
			name:  "estado_confirmado_forzado",
			extra: `"status": "CONFIRMED"`,
		},
		{
			name:  "usuario_y_estado_manipulados",
			extra: `"userId": 999999, "status": "CANCELLED"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()

			// Simula el contexto ya autenticado que entrega
			// el middleware de producción.
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("localUser", models.LocalAuthUser{
					ID:      42,
					IsAdmin: true,
				})
				return c.Next()
			})

			app.Post("/reservations", CreateReservation)

			body := `{
				"resourceId": 1,
				"startTime": "2026-12-01T10:00:00-03:00",
				"durationMinutes": 60,
			` + tc.extra + `}`

			request := httptest.NewRequest(
				http.MethodPost,
				"/reservations",
				strings.NewReader(body),
			)
			request.Header.Set(
				"Content-Type",
				"application/json",
			)

			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()

			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf(
					"HTTP %d; esperado 400",
					response.StatusCode,
				)
			}

			var result struct {
				Error string `json:"error"`
			}

			if err := json.NewDecoder(
				response.Body,
			).Decode(&result); err != nil {
				t.Fatalf("respuesta JSON: %v", err)
			}

			expected := "Datos inválidos o campos no permitidos"

			if result.Error != expected {
				t.Fatalf(
					"error público %q; esperado %q",
					result.Error,
					expected,
				)
			}
		})
	}
}

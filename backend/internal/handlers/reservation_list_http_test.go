package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestAPI002InvalidReservationFiltersHTTP(t *testing.T) {
	app := fiber.New()

	// Montaje aislado del handler: prueba la validación de
	// parámetros, no sustituye la autorización del router real.
	app.Get("/api/reservations", GetReservations)

	cases := []struct {
		name  string
		query string
	}{
		{
			name:  "fecha invalida",
			query: "date=2026-02-30",
		},
		{
			name:  "fecha y rango incompatibles",
			query: "date=2026-11-25&from=2026-11-01",
		},
		{
			name:  "fecha y limite superior incompatibles",
			query: "date=2026-11-25&to=2026-12-01",
		},
		{
			name:  "desde invalido",
			query: "from=ayer",
		},
		{
			name:  "hasta invalido",
			query: "to=manana",
		},
		{
			name:  "rango invertido",
			query: "from=2026-12-01&to=2026-11-01",
		},
		{
			name:  "rango vacio",
			query: "from=2026-11-25&to=2026-11-25",
		},
		{
			name:  "estado invalido",
			query: "status=UNKNOWN",
		},
		{
			name:  "inyeccion en estado",
			query: "status=CONFIRMED%27%20OR%20TRUE",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				"/api/reservations?"+tc.query,
				nil,
			)

			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != fiber.StatusBadRequest {
				t.Fatalf(
					"status inesperado: %d, esperado: 400",
					resp.StatusCode,
				)
			}

			var payload struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
				t.Fatalf("respuesta JSON invalida: %v", err)
			}
			if payload.Error == "" {
				t.Fatal("respuesta 400 sin mensaje de error")
			}
		})
	}
}

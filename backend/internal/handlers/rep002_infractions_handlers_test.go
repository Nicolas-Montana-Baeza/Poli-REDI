package handlers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/models"
)

func TestREP002CreateValidation(t *testing.T) {
	valid := "Motivo administrativo documentado"

	cases := []struct {
		name   string
		reason string
		want   bool
	}{
		{"valido", valid, true},
		{"espacios", "  " + valid + "  ", true},
		{"vacio", "", false},
		{"muy corto", "breve", false},
		{"muy largo", strings.Repeat("á", 2001), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := models.AdminCreateInfractionRequest{
				Reason: tc.reason,
			}

			got := validateREP002Create(&request)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	zero := 0
	request := models.AdminCreateInfractionRequest{
		ReservationID: &zero,
		Reason:        "Motivo suficientemente documentado",
	}

	if validateREP002Create(&request) {
		t.Fatal("reserva cero debe rechazarse")
	}
}

func TestREP002BridgeNilFailsClosed(t *testing.T) {
	app := fiber.New()

	app.Post(
		"/admin/users/:id/infractions",
		REP002CreateInfractionViaBridge(nil),
	)

	app.Get(
		"/admin/users/:id/infractions",
		REP002ListInfractionsViaBridge(nil),
	)

	for _, method := range []string{
		http.MethodPost,
		http.MethodGet,
	} {
		req, err := http.NewRequest(
			method,
			"http://localhost/admin/users/1/infractions",
			nil,
		)
		if err != nil {
			t.Fatal(err)
		}

		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf(
				"%s: expected 503, got %d",
				method, resp.StatusCode,
			)
		}
	}
}

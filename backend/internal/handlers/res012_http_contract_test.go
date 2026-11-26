package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/repositories"
	"poli-redi-api/internal/reservationrules"
)

func TestRES012FrequencyPublicErrorContract(t *testing.T) {
	location, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		created  time.Time
		days     int
		expected string
	}{
		{
			name: "martes siguiente",
			created: time.Date(
				2026, 11, 24, 19, 0, 0, 0, location,
			),
			days:     7,
			expected: "2026-12-01",
		},
		{
			name: "cambio de horario de verano",
			created: time.Date(
				2026, 9, 5, 19, 0, 0, 0, location,
			),
			days:     7,
			expected: "2026-09-12",
		},
		{
			name: "frecuencia de diez dias",
			created: time.Date(
				2026, 11, 24, 19, 0, 0, 0, location,
			),
			days:     10,
			expected: "2026-12-04",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			next := reservationrules.NextRequestDate(
				tc.created,
				tc.days,
				location,
			)

			frequencyErr := repositories.RequestFrequencyError{
				NextDate: next,
			}

			status, message := createReservationPublicError(
				frequencyErr,
			)

			if status != http.StatusBadRequest {
				t.Fatalf(
					"HTTP %d, esperado 400",
					status,
				)
			}

			expectedMessage :=
				"ya tienes una solicitud vigente; " +
					"proxima fecha permitida: " +
					tc.expected

			if message != expectedMessage {
				t.Fatalf(
					"mensaje: %q; esperado %q",
					message,
					expectedMessage,
				)
			}

			if next.Location().String() != "America/Santiago" {
				t.Fatalf(
					"zona de negocio incorrecta: %v",
					next.Location(),
				)
			}
		})
	}
}

func TestRES012UnauthenticatedRequestCannotSpoofUser(t *testing.T) {
	app := fiber.New()

	app.Post("/reservations", CreateReservation)

	payload := `{
		"userId": 999999,
		"status": "CONFIRMED",
		"resourceId": 1,
		"startTime": "2026-12-01T10:00:00-03:00",
		"durationMinutes": 60
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/reservations",
		strings.NewReader(payload),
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

	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf(
			"solicitud sin autenticar obtuvo HTTP %d, esperado 401",
			response.StatusCode,
		)
	}
}

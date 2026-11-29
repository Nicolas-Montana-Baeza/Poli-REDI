package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestDISPLAY001RejectsInvalidDates(t *testing.T) {
	app := fiber.New()
	app.Get("/api/public/schedule", GetPublicSchedule)

	invalid := []string{
		"date=1900-01-01",
		"date=2100-01-01",
		"date=2026-02-30",
		"date=invalid",
		"date=2026-1-2",
	}

	for _, query := range invalid {
		req := httptest.NewRequest(
			"GET",
			"/api/public/schedule?"+query,
			nil,
		)

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}

		if resp.StatusCode != fiber.StatusBadRequest {
			t.Errorf(
				"%s: HTTP %d, se esperaba 400",
				query,
				resp.StatusCode,
			)
		}

		resp.Body.Close()
	}
}

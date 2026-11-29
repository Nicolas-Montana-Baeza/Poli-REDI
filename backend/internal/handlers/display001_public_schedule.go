package handlers

import (
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/services"

	"github.com/gofiber/fiber/v2"
)

// GetPublicSchedule entrega la programación del día institucional actual,
// con un DTO cerrado y sin autenticación ni operaciones de escritura.
// La ruta solo se registra con DISPLAY001_ENABLED=true.
func GetPublicSchedule(c *fiber.Ctx) error {
	now := businessclock.Now()
	location := businessclock.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	day := today

	c.Set("Cache-Control", "no-store")

	if requested := c.Query("date"); requested != "" {
		if len(requested) != 10 {
			return fiber.NewError(fiber.StatusBadRequest, "Fecha no válida")
		}

		parsed, parseErr := time.ParseInLocation(
			"2006-01-02", requested, location,
		)
		if parseErr != nil || parsed.Format("2006-01-02") != requested {
			return fiber.NewError(fiber.StatusBadRequest, "Fecha no válida")
		}

		if parsed.Before(today.AddDate(0, 0, -7)) ||
			parsed.After(today.AddDate(0, 0, 7)) {
			return fiber.NewError(
				fiber.StatusBadRequest,
				"Fecha fuera del rango permitido",
			)
		}

		day = parsed
	}

	tomorrow := day.AddDate(0, 0, 1) // Respeta cambios de horario de verano.

	items, err := services.GetPublicScheduleItems(day, tomorrow)
	c.Set("Cache-Control", "no-store")
	if err != nil {
		sec005LogInternalFailure("display001_public_schedule", err)
		return sec005WritePublicError(c, fiber.StatusInternalServerError,
			"No se pudo cargar el cronograma")
	}
	return c.JSON(fiber.Map{
		"date":        day.Format("2006-01-02"),
		"timeZone":    location.String(),
		"generatedAt": now.Format(time.RFC3339),
		"entries":     items,
	})
}

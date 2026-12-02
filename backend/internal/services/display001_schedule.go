package services

import (
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/repositories"
)

// GetPublicScheduleItems es una lectura: no ejecuta runReservationHousekeeping
// ni modifica reservas, participantes, bloqueos o programación institucional.
func GetPublicScheduleItems(from, to time.Time) ([]models.PublicScheduleItem, error) {
	items, err := getAvailabilityItemsWithReservations(from, to,
		func() ([]models.Reservation, error) {
			return repositories.GetPublicActiveReservationsForAvailability(
				from, to, businessclock.Now(),
			)
		},
	)
	if err != nil {
		return nil, err
	}
	return projectPublicScheduleItems(items), nil
}

// Proyección explícita para una pantalla pública. El modelo de disponibilidad
// sí contiene datos personales; por eso no se serializa ni se devuelve aquí.
func projectPublicScheduleItems(items []models.AvailabilityItem) []models.PublicScheduleItem {
	result := make([]models.PublicScheduleItem, 0, len(items))
	for _, item := range items {
		if item.DurationMinutes <= 0 || item.StartTime.IsZero() {
			continue
		}
		switch item.Status {
		case "CANCELLED", "REJECTED", "EXPIRED":
			continue
		}

		kind, label := "reservation", "Reserva particular"
		if item.IsAvailabilityBlock || item.Type == "blocked" {
			kind, label = "blocked", "No disponible"
		} else if item.IsScheduledActivity || item.Type == "scheduled" {
			kind, label = "institutional", "Actividad institucional"
			if item.ActivityType == "WORKSHOP" {
				label = "Taller deportivo"
			}
		}

		resourceName := item.ResourceName
		if resourceName == "" {
			resourceName = "Recurso deportivo"
		}
		result = append(result, models.PublicScheduleItem{
			ResourceID:      item.ResourceID,
			ResourceName:    resourceName,
			StartTime:       item.StartTime,
			DurationMinutes: item.DurationMinutes,
			Kind:            kind,
			Label:           label,
		})
	}
	return result
}

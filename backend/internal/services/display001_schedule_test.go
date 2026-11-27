package services

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

func TestDISPLAY001PublicProjectionDoesNotLeakPersonalData(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	inputs := []models.AvailabilityItem{
		{ID: 12, UserID: 44, ResourceID: 2, ResourceName: "Cancha 2",
			StartTime: now, DurationMinutes: 60, Status: "CONFIRMED",
			Title: "Evento secreto", UserFullName: "Nombre privado",
			UserEmail: "persona@privado.example", UserRUT: "11111111-1",
			AvailabilityKey: "reservation-secret"},
		{ID: 2, ResourceID: 1, ResourceName: "Cancha 1",
			StartTime: now.Add(time.Hour), DurationMinutes: 60, Status: "CONFIRMED",
			Type: "scheduled", IsScheduledActivity: true,
			Title: "Actividad interna privada"},
		{ID: 3, ResourceID: 3, ResourceName: "Sala multiuso",
			StartTime: now.Add(2 * time.Hour), DurationMinutes: 60,
			Type: "blocked", IsAvailabilityBlock: true,
			Title: "Bloqueo confidencial"},
		{ID: 4, ResourceID: 4, ResourceName: "Cancha 3",
			StartTime: now.Add(3 * time.Hour), DurationMinutes: 60,
			Status: "CANCELLED"},
	}
	projected := projectPublicScheduleItems(inputs)
	if len(projected) != 3 {
		t.Fatalf("obtuvo %d entradas, esperadas 3", len(projected))
	}
	if projected[0].Label != "Reserva particular" ||
		projected[1].Label != "Actividad institucional" ||
		projected[2].Label != "No disponible" {
		t.Fatalf("categorías inesperadas: %+v", projected)
	}
	data, err := json.Marshal(projected)
	if err != nil {
		t.Fatal(err)
	}
	serialized := string(data)
	for _, forbidden := range []string{
		"userId", "userFullName", "userEmail", "userRut",
		"title", "availabilityKey", "joinCode", "reservationId",
		"Nombre privado", "persona@privado.example", "11111111-1",
		"Evento secreto", "Actividad interna privada", "Bloqueo confidencial",
	} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("proyección filtró mal %q: %s", forbidden, serialized)
		}
	}
}

func TestDISPLAY001ProjectionHandlesPendingAndWorkshop(t *testing.T) {
	now := time.Now()
	items := projectPublicScheduleItems([]models.AvailabilityItem{
		{ResourceID: 1, StartTime: now, DurationMinutes: 30, Status: "PENDING"},
		{ResourceID: 2, StartTime: now, DurationMinutes: 60,
			IsScheduledActivity: true, ActivityType: "WORKSHOP"},
	})
	if len(items) != 2 || items[0].Kind != "reservation" ||
		items[1].Label != "Taller deportivo" {
		t.Fatalf("proyección incorrecta: %+v", items)
	}
}

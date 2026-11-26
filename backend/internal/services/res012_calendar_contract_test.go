package services

import (
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

func TestRES012ServiceWindowCalendarBoundaries(t *testing.T) {
	zone, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, zone)
	firstDate := time.Date(2026, 11, 24, 10, 0, 0, 0, zone)

	policyA := models.ReservationPolicy{
		ReservableWindowDays: 7,
		RequestFrequencyDays: 7,
		OpeningMinute:        480,
		ClosingMinute:        1320,
		SlotIntervalMinutes:  15,
		AllowedDurations:     []int{60},
	}

	policyB := policyA
	policyB.ReservableWindowDays = 10
	policyB.RequestFrequencyDays = 10

	cases := []struct {
		name       string
		policy     models.ReservationPolicy
		offsetDays int
		allowed    bool
	}{
		{"A_martes_inicial", policyA, 0, true},
		{"A_lunes_limite", policyA, 6, true},
		{"A_martes_fuera", policyA, 7, false},
		{"A_jueves_fuera", policyA, 9, false},
		{"B_martes_inicial", policyB, 0, true},
		{"B_martes_siguiente", policyB, 7, true},
		{"B_jueves_limite", policyB, 9, true},
		{"B_viernes_fuera", policyB, 10, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reservation := models.Reservation{
				StartTime:       firstDate.AddDate(0, 0, tc.offsetDays),
				DurationMinutes: 60,
			}

			err := validateReservationPolicySnapshot(
				reservation, now, tc.policy,
			)

			if tc.allowed && err != nil {
				t.Fatalf("fecha permitida rechazada: %v", err)
			}

			if !tc.allowed && err == nil {
				t.Fatal("fecha fuera de ventana aceptada")
			}
		})
	}
}

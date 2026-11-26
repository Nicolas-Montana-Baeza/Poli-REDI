package reservationrules

import (
	"testing"
	"time"
)

func TestRES012SevenDayInclusiveWindow(t *testing.T) {
	zone, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	// Martes 24 de noviembre de 2026.
	now := time.Date(2026, 11, 24, 12, 0, 0, 0, zone)

	cases := []struct {
		name       string
		day        int
		shouldPass bool
	}{
		{"martes_actual", 24, true},
		{"miercoles", 25, true},
		{"lunes_siguiente", 30, true},
		{"martes_posterior", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			month, day := time.November, tc.day
			if tc.day == 0 {
				month, day = time.December, 1
			}
			candidate := time.Date(
				2026, month, day,
				10, 0, 0, 0, zone,
			)

			err := ValidateReservableWindow(now, candidate, 7)

			if tc.shouldPass && err != nil {
				t.Fatalf("fecha válida rechazada: %v", err)
			}
			if !tc.shouldPass && err == nil {
				t.Fatal("fecha fuera de ventana aceptada")
			}
		})
	}
}

func TestRES012NextRequestDateUsesCreationDay(t *testing.T) {
	zone, err := time.LoadLocation("America/Santiago")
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
			"martes_siguiente",
			time.Date(2026, 11, 24, 19, 0, 0, 0, zone),
			7,
			"2026-12-01",
		},
		{
			"cruce_horario_verano",
			time.Date(2026, 9, 5, 19, 0, 0, 0, zone),
			7,
			"2026-09-12",
		},
		{
			"politica_diez_dias",
			time.Date(2026, 11, 24, 19, 0, 0, 0, zone),
			10,
			"2026-12-04",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			next := NextRequestDate(
				tc.created, tc.days, zone,
			)

			if got := next.Format("2006-01-02"); got != tc.expected {
				t.Fatalf(
					"próxima fecha %q, esperada %q",
					got, tc.expected,
				)
			}
		})
	}
}

func TestRES012WindowChangesWithPolicyDays(t *testing.T) {
	zone, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 11, 24, 12, 0, 0, 0, zone)
	candidate := time.Date(
		2026, 12, 3, 10, 0, 0, 0, zone,
	)

	if err := ValidateReservableWindow(now, candidate, 7); err == nil {
		t.Fatal("ventana de siete días admitió fecha lejana")
	}

	if err := ValidateReservableWindow(now, candidate, 10); err != nil {
		t.Fatalf("ventana de diez días rechazó fecha válida: %v", err)
	}
}

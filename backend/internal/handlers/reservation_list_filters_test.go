package handlers

import (
	"testing"
	"time"
)

func TestAPI002ReservationListFilters(t *testing.T) {
	t.Run("sin filtros", func(t *testing.T) {
		got, err := parseReservationListFilters("", "", "", "")
		if err != nil || got.From != nil || got.To != nil ||
			got.Status != "" {
			t.Fatalf("resultado inesperado: %+v, %v", got, err)
		}
	})

	t.Run("fecha individual en Chile", func(t *testing.T) {
		got, err := parseReservationListFilters(
			"2026-11-25", "", "", "confirmed",
		)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != "CONFIRMED" ||
			got.From.Format("2006-01-02") != "2026-11-25" ||
			got.To.Format("2006-01-02") != "2026-11-26" {
			t.Fatalf("filtro inesperado: %+v", got)
		}
		if got.To.Sub(*got.From) < 23*time.Hour ||
			got.To.Sub(*got.From) > 25*time.Hour {
			t.Fatal("día fuera de rango")
		}
	})

	t.Run("rango combinado", func(t *testing.T) {
		got, err := parseReservationListFilters(
			"", "2026-11-01", "2026-12-01", "PENDING",
		)
		if err != nil || got.From == nil || got.To == nil ||
			got.Status != "PENDING" {
			t.Fatalf("resultado inesperado: %+v, %v", got, err)
		}
	})

	t.Run("límites independientes", func(t *testing.T) {
		for _, values := range [][2]string{
			{"2026-11-01", ""},
			{"", "2026-12-01"},
		} {
			_, err := parseReservationListFilters(
				"", values[0], values[1], "",
			)
			if err != nil {
				t.Fatal(err)
			}
		}
	})

	tests := []struct {
		name   string
		date   string
		from   string
		to     string
		status string
	}{
		{"fecha invalida", "25-11-2026", "", "", ""},
		{"fecha mezclada", "2026-11-25", "2026-11-01", "", ""},
		{"rango invertido", "", "2026-12-01", "2026-11-01", ""},
		{"rango vacio", "", "2026-11-25", "2026-11-25", ""},
		{"estado invalido", "", "", "", "CONFIRMED' OR TRUE"},
		{"limite invalido", "", "ayer", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseReservationListFilters(
				tt.date, tt.from, tt.to, tt.status,
			); err == nil {
				t.Fatal("se esperaba error de validación")
			}
		})
	}
}

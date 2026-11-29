package services

import (
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

func TestQA001CreateReservationInputGuards(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	valid := models.Reservation{
		UserID:          7,
		ResourceID:      2,
		StartTime:       now.Add(24 * time.Hour),
		DurationMinutes: 60,
	}

	cases := []struct {
		name    string
		change  func(*models.Reservation)
		wantErr string
	}{
		{
			name: "usuario autenticado ausente",
			change: func(r *models.Reservation) {
				r.UserID = 0
			},
			wantErr: "usuario autenticado",
		},
		{
			name: "instalacion ausente",
			change: func(r *models.Reservation) {
				r.ResourceID = 0
			},
			wantErr: "instalaci",
		},
		{
			name: "fecha de inicio ausente",
			change: func(r *models.Reservation) {
				r.StartTime = time.Time{}
			},
			wantErr: "fecha y hora",
		},
		{
			name: "fecha anterior al reloj inyectado",
			change: func(r *models.Reservation) {
				r.StartTime = now.Add(-time.Minute)
			},
			wantErr: "pasado",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reservation := valid
			tc.change(&reservation)

			_, err := createReservationAt(reservation, now)

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf(
					"error = %v; esperado texto %q",
					err, tc.wantErr,
				)
			}
		})
	}
}

func TestQA001CancelReservationInputGuards(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		id      int
		actor   models.LocalAuthUser
		wantErr string
	}{
		{
			name:    "reserva sin identificador",
			id:      0,
			actor:   models.LocalAuthUser{ID: 7},
			wantErr: "identificar la reserva",
		},
		{
			name:    "identificador negativo",
			id:      -1,
			actor:   models.LocalAuthUser{ID: 7},
			wantErr: "identificar la reserva",
		},
		{
			name:    "cancelacion sin usuario",
			id:      15,
			actor:   models.LocalAuthUser{},
			wantErr: "usuario autenticado",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := cancelReservationAt(tc.id, tc.actor, now)

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf(
					"error = %v; esperado texto %q",
					err, tc.wantErr,
				)
			}
		})
	}
}

func TestQA001MyReservationsRequiresUser(t *testing.T) {
	_, err := GetMyReservations(0)

	if err == nil || !strings.Contains(err.Error(), "usuario autenticado") {
		t.Fatalf("se esperaba rechazo sin identidad: %v", err)
	}
}

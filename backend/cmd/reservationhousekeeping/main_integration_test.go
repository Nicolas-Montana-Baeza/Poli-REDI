//go:build integration

package main

import (
	"context"
	"os"
	"testing"
	"time"

	"poli-redi-api/internal/database"
)

func TestHousekeepingEphemeral(t *testing.T) {
	guard := os.Getenv("POLIREDI_DISPLAY001_GUARD")
	if guard == "" {
		t.Skip("requiere laboratorio aislado")
	}

	if err := database.Connect(); err != nil {
		t.Fatal("conexion fallida")
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	var nonce string
	if err := database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM display001_ephemeral_guard",
	).Scan(&nonce); err != nil || nonce != guard {
		t.Fatal("aislamiento no acreditado")
	}

	var id int
	var deadline time.Time

	err := database.DB.QueryRowContext(ctx, `
        SELECT r.id, r.start_time - make_interval(
            mins => p.confirmation_deadline_minutes
        )
        FROM reservations r
        JOIN reservation_policies p ON p.id = r.policy_id
        WHERE r.join_code_hash = repeat('a', 64)
    `).Scan(&id, &deadline)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		instant  time.Time
		expected int64
	}{
		{"antes", deadline.Add(-time.Millisecond), 0},
		{"limite", deadline, 0},
		{"despues", deadline.Add(time.Millisecond), 1},
		{"repeticion", deadline.Add(time.Second), 0},
	}

	for _, tc := range cases {
		count, err := runAt(ctx, tc.instant)
		if err != nil || count != tc.expected {
			t.Fatalf("%s: resultado inesperado %d / %v",
				tc.name, count, err)
		}
		t.Logf("HOUSEKEEPING-%s-PASS", tc.name)
	}

	var status, reason string
	err = database.DB.QueryRowContext(ctx, `
        SELECT status, cancellation_reason
        FROM reservations WHERE id = $1
    `, id).Scan(&status, &reason)

	if err != nil || status != "CANCELLED" ||
		reason != "MINIMUM_NOT_MET" {
		t.Fatal("cancelacion persistente incorrecta")
	}

	var count int
	err = database.DB.QueryRowContext(ctx, `
        SELECT count(*)
        FROM notifications
        WHERE reservation_id = $1
          AND type = 'MINIMUM_NOT_MET'
    `, id).Scan(&count)

	if err != nil || count != 1 {
		t.Fatal("notificacion ausente o duplicada")
	}

	t.Log("HOUSEKEEPING-PERSISTENCE-NOTIFICATION-PASS")
}

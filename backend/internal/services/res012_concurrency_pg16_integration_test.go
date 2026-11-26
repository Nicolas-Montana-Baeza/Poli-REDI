//go:build integration

package services

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/repositories"
)

func TestRES012ConcurrentFrequencyPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero exclusivo")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Path != "/poliredi" {
		t.Fatal("DATABASE_URL no autorizada")
	}

	userID, err := strconv.Atoi(os.Getenv("RES012_RACE_USER_ID"))
	if err != nil || userID <= 0 {
		t.Fatal("usuario de prueba invalido")
	}

	resourceID, err := strconv.Atoi(os.Getenv("RES012_RACE_RESOURCE_ID"))
	if err != nil || resourceID <= 0 {
		t.Fatal("recurso de prueba invalido")
	}

	if err := businessclock.Configure("America/Santiago"); err != nil {
		t.Fatal(err)
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	database.DB.SetMaxOpenConns(5)

	ctx, cancel := context.WithTimeout(
		context.Background(), 90*time.Second,
	)
	defer cancel()

	var guard string
	err = database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&guard)

	if err != nil || guard == "" ||
		guard != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("guardia efimera no verificada")
	}

	policy, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	if policy.ReservableWindowDays < 2 ||
		policy.SlotIntervalMinutes <= 0 ||
		policy.OpeningMinute%policy.SlotIntervalMinutes != 0 ||
		policy.OpeningMinute+180 > policy.ClosingMinute {
		t.Fatal("politica incompatible con fixture de concurrencia")
	}

	allowed := false
	for _, id := range policy.ResourceIDs {
		if id == resourceID {
			allowed = true
		}
	}
	if !allowed {
		t.Fatal("recurso de prueba fuera de politica")
	}

	group := false
	for _, item := range policy.GroupResources {
		if item.ResourceID == resourceID {
			group = true
		}
	}
	if !group {
		t.Fatal("recurso de prueba no configurado como grupal")
	}

	var activityID int
	err = database.DB.QueryRowContext(ctx, `
		SELECT id
		FROM public.activities
		WHERE name = 'Fútbol'
		  AND is_active = true
		LIMIT 1
	`).Scan(&activityID)
	if err != nil {
		t.Fatal(err)
	}

	now := businessclock.Now()
	tomorrow := now.AddDate(0, 0, 1)

	first := time.Date(
		tomorrow.Year(), tomorrow.Month(), tomorrow.Day(),
		policy.OpeningMinute/60,
		policy.OpeningMinute%60,
		0, 0, businessclock.Location(),
	)

	second := first.Add(120 * time.Minute)

	type result struct {
		reservation models.Reservation
		err         error
	}

	results := make(chan result, 2)
	start := make(chan struct{})

	for _, when := range []time.Time{first, second} {
		go func(when time.Time) {
			<-start

			reservation, err := CreateReservation(
				models.Reservation{
					UserID:          userID,
					ResourceID:      resourceID,
					ActivityID:      &activityID,
					StartTime:       when,
					DurationMinutes: 60,
				},
			)
			results <- result{reservation, err}
		}(when)
	}

	close(start)

	successes := 0
	failures := 0

	for i := 0; i < 2; i++ {
		outcome := <-results

		if outcome.err == nil {
			successes++

			if outcome.reservation.Status !=
				models.ReservationStatusPending {
				t.Fatalf(
					"reserva creada sin PENDING: %s",
					outcome.reservation.Status,
				)
			}
			continue
		}

		failures++

		var frequency repositories.RequestFrequencyError

		frequencyRejected := errors.As(
			outcome.err, &frequency,
		)

		serializationRejected := strings.Contains(
			outcome.err.Error(),
			"compitio con otra operacion",
		)

		if !frequencyRejected && !serializationRejected {
			t.Fatalf(
				"rechazo no relacionado con frecuencia: %v",
				outcome.err,
			)
		}
	}

	if successes != 1 || failures != 1 {
		t.Fatalf(
			"resultado inseguro: exitos=%d rechazos=%d",
			successes, failures,
		)
	}

	var persisted int
	err = database.DB.QueryRowContext(ctx, `
		SELECT count(*)
		FROM public.reservations
		WHERE user_id = $1
		  AND reservation_mode_snapshot = 'RESERVABLE'
		  AND status IN ('PENDING', 'CONFIRMED')
	`, userID).Scan(&persisted)

	if err != nil {
		t.Fatal(err)
	}

	if persisted != 1 {
		t.Fatalf(
			"esperada una reserva persistida, encontradas %d",
			persisted,
		)
	}

	t.Log("PASS: dos solicitudes simultaneas")
	t.Log("PASS: una sola solicitud aceptada")
	t.Log("PASS: una sola reserva persistida")
	t.Log("RES012-CONCURRENCY-PG16-PASS")
}

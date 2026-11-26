//go:build integration

package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/repositories"
	"poli-redi-api/internal/reservationrules"
)

func TestRES012HistoricalFrequencyPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero exclusivo")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Path != "/poliredi" {
		t.Fatal("base de datos no autorizada")
	}

	if err := businessclock.Configure("America/Santiago"); err != nil {
		t.Fatal(err)
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 90*time.Second,
	)
	defer cancel()

	var guard string
	err = database.DB.QueryRowContext(ctx, `
		SELECT nonce FROM public.res012_ephemeral_test_guard
	`).Scan(&guard)

	if err != nil || guard == "" ||
		guard != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("guardia de PostgreSQL efimero invalida")
	}

	var userID, adminID, activityID int

	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM public.users
		WHERE email = 'res012-history@example.invalid'
		  AND is_admin = true
		  AND is_blocked = false
	`).Scan(&userID)
	if err != nil {
		t.Fatalf("usuario del fixture: %v", err)
	}

	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM public.users
		WHERE lower(email) = 'admin@poliredi.local'
		  AND is_admin = true
		  AND is_blocked = false
		LIMIT 1
	`).Scan(&adminID)
	if err != nil {
		t.Fatalf("administrador del fixture: %v", err)
	}

	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM public.activities
		WHERE name = 'Fútbol'
		  AND is_active = true
		LIMIT 1
	`).Scan(&activityID)
	if err != nil {
		t.Fatalf("actividad del fixture: %v", err)
	}

	// 1. Obtener la politica original.
	original, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	if original.RequestFrequencyDays <= 0 ||
		original.ReservableWindowDays < 2 {
		t.Fatal("politica original invalida")
	}

	resourceID := 0
	for _, group := range original.GroupResources {
		for _, allowed := range original.ResourceIDs {
			if group.ResourceID == allowed {
				resourceID = allowed
				break
			}
		}
		if resourceID != 0 {
			break
		}
	}
	if resourceID == 0 {
		t.Fatal("fixture sin recurso grupal habilitado")
	}

	duration := 0
	for _, allowed := range original.AllowedDurations {
		if allowed == 60 {
			duration = 60
		}
	}
	if duration == 0 || original.SlotIntervalMinutes <= 0 {
		t.Fatal("politica sin horario de prueba valido")
	}

	// 2. Crear una reserva historica PENDING.
	// Buscar un horario valido sin cambiar la politica.
	now := businessclock.Now()
	today := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, businessclock.Location(),
	)

	firstMinute := ((original.OpeningMinute + original.SlotIntervalMinutes - 1) / original.SlotIntervalMinutes) * original.SlotIntervalMinutes

	maxDay := original.ReservableWindowDays - 1
	if maxDay > 5 {
		maxDay = 5
	}

	var first models.Reservation
	var lastError error

search:
	for day := 1; day <= maxDay; day++ {
		date := today.AddDate(0, 0, day)

		for minute := firstMinute; minute+duration <= original.ClosingMinute; minute += original.SlotIntervalMinutes {

			start := time.Date(
				date.Year(), date.Month(), date.Day(),
				minute/60, minute%60,
				0, 0, businessclock.Location(),
			)

			first, err = CreateReservation(models.Reservation{
				UserID:          userID,
				ResourceID:      resourceID,
				ActivityID:      &activityID,
				StartTime:       start,
				DurationMinutes: duration,
			})

			if err == nil {
				break search
			}
			lastError = err
		}
	}

	if first.ID <= 0 {
		t.Fatalf(
			"no se pudo crear reserva historica: %v",
			lastError,
		)
	}
	if first.Status != models.ReservationStatusPending {
		t.Fatalf("estado inicial inesperado: %s", first.Status)
	}

	var originalPolicyID int
	err = database.DB.QueryRowContext(ctx, `
		SELECT policy_id
		FROM public.reservations
		WHERE id = $1
	`, first.ID).Scan(&originalPolicyID)

	if err != nil || originalPolicyID != original.ID {
		t.Fatalf(
			"policy_id historico: %d, original %d, error %v",
			originalPolicyID, original.ID, err,
		)
	}

	t.Log("PASS: reserva historica vinculada a politica A")

	// 3. Publicar una politica B con frecuencia distinta.
	// Se preservan recursos, reglas grupales y horarios.
	groupRules := append(
		[]models.PolicyGroupResource{},
		original.GroupResources...,
	)

	request := models.PublishReservationPolicyRequest{
		ExpectedPolicyID: original.ID,

		ReservableWindowDays: original.ReservableWindowDays + 1,
		RequestFrequencyDays: original.RequestFrequencyDays + 3,

		ConfirmationDeadlineMinutes: original.ConfirmationDeadlineMinutes,
		MinimumParticipants:         original.MinimumParticipants,
		OpeningMinute:               original.OpeningMinute,
		ClosingMinute:               original.ClosingMinute,
		SlotIntervalMinutes:         original.SlotIntervalMinutes,

		AllowedDurations: append(
			[]int{}, original.AllowedDurations...,
		),
		ResourceIDs: append(
			[]int{}, original.ResourceIDs...,
		),
		GroupResources: &groupRules,
	}

	key := fmt.Sprintf(
		"res012-history-%d-%d",
		original.ID, time.Now().UnixNano(),
	)

	published, replayed, err := PublishReservationPolicy(
		request, adminID, key,
	)
	if err != nil {
		t.Fatalf("publicar politica B: %v", err)
	}
	if replayed || published.ID == original.ID {
		t.Fatal("la politica B no representa una version nueva")
	}

	active, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}
	if active.ID != published.ID ||
		active.RequestFrequencyDays != request.RequestFrequencyDays ||
		active.ReservableWindowDays != request.ReservableWindowDays {
		t.Fatalf(
			"politica B no aplicada: %+v",
			active,
		)
	}

	t.Log("PASS: politica B publicada con frecuencia distinta")

	// 4. La reserva anterior mantiene su policy_id.
	var storedPolicyID, storedFrequency int
	err = database.DB.QueryRowContext(ctx, `
		SELECT r.policy_id, p.request_frequency_days
		FROM public.reservations r
		JOIN public.reservation_policies p
		  ON p.id = r.policy_id
		WHERE r.id = $1
	`, first.ID).Scan(
		&storedPolicyID,
		&storedFrequency,
	)
	if err != nil {
		t.Fatal(err)
	}

	if storedPolicyID != original.ID ||
		storedFrequency != original.RequestFrequencyDays {
		t.Fatalf(
			"historial reinterpretado: policy=%d frequency=%d",
			storedPolicyID, storedFrequency,
		)
	}

	createdAt, frequencyDays, err :=
		repositories.GetLatestConsumingReservation(userID)
	if err != nil {
		t.Fatal(err)
	}
	if frequencyDays != original.RequestFrequencyDays {
		t.Fatalf(
			"frecuencia historica alterada: %d",
			frequencyDays,
		)
	}

	expectedOldNext := reservationrules.NextRequestDate(
		createdAt, frequencyDays,
		businessclock.Location(),
	)

	// 5. Incluso tras publicar B, el rechazo de una
	// segunda solicitud debe respetar A.
	_, err = CreateReservation(models.Reservation{
		UserID:          userID,
		ResourceID:      resourceID,
		ActivityID:      &activityID,
		StartTime:       first.StartTime,
		DurationMinutes: duration,
	})

	var frequencyError repositories.RequestFrequencyError
	if !errors.As(err, &frequencyError) {
		t.Fatalf(
			"no se aplico frecuencia historica: %v",
			err,
		)
	}
	if !frequencyError.NextDate.Equal(expectedOldNext) {
		t.Fatalf(
			"proxima fecha historica incorrecta: %s != %s",
			frequencyError.NextDate,
			expectedOldNext,
		)
	}

	t.Log("PASS: reserva A conserva frecuencia y proxima fecha")

	// 6. Cancelar A y crear una nueva reserva bajo B.
	cancelled, err := CancelReservation(
		first.ID,
		models.LocalAuthUser{
			ID:      userID,
			IsAdmin: true,
		},
	)
	if err != nil {
		t.Fatalf("cancelar reserva A: %v", err)
	}
	if cancelled.Status != models.ReservationStatusCancelled {
		t.Fatalf(
			"cancelacion inesperada: %s",
			cancelled.Status,
		)
	}

	next, err := CreateReservation(models.Reservation{
		UserID:          userID,
		ResourceID:      resourceID,
		ActivityID:      &activityID,
		StartTime:       first.StartTime,
		DurationMinutes: duration,
	})
	if err != nil {
		t.Fatalf("crear reserva bajo politica B: %v", err)
	}

	if next.ID == first.ID {
		t.Fatal("no se creo una reserva nueva")
	}

	var nextPolicyID int
	err = database.DB.QueryRowContext(ctx, `
		SELECT policy_id
		FROM public.reservations
		WHERE id = $1
	`, next.ID).Scan(&nextPolicyID)
	if err != nil {
		t.Fatal(err)
	}

	if nextPolicyID != published.ID {
		t.Fatalf(
			"nueva reserva no usa politica B: %d != %d",
			nextPolicyID,
			published.ID,
		)
	}

	_, newFrequencyDays, err :=
		repositories.GetLatestConsumingReservation(userID)
	if err != nil {
		t.Fatal(err)
	}

	if newFrequencyDays != request.RequestFrequencyDays {
		t.Fatalf(
			"nueva frecuencia incorrecta: %d != %d",
			newFrequencyDays,
			request.RequestFrequencyDays,
		)
	}

	t.Log("PASS: reserva nueva usa frecuencia de politica B")
	t.Log("PASS: historial permanece asociado a politica A")
	t.Log("RES012-HISTORICAL-FREQUENCY-PG16-PASS")
}

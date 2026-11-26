//go:build integration

package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/repositories"
	"poli-redi-api/internal/reservationrules"
)

// TestRES012FrequencyDayBoundaryPostgresIntegration comprueba el cambio de
// fecha para una frecuencia historica de siete dias y el versionado A -> B.
// El reloj inyectado controla la regla Go, no CURRENT_TIMESTAMP ni created_at.
func TestRES012FrequencyDayBoundaryPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero exclusivo")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil || u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" || u.Path != "/poliredi" {
		t.Fatal("DATABASE_URL no autorizada")
	}
	if err := businessclock.Configure("America/Santiago"); err != nil {
		t.Fatal(err)
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var nonce string
	if err := database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&nonce); err != nil || nonce == "" ||
		nonce != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("guarda de base efimera invalida")
	}

	getUser := func(name string) int {
		t.Helper()
		id, err := strconv.Atoi(os.Getenv(name))
		if err != nil || id <= 0 {
			t.Fatalf("fixture de usuario invalido: %s", name)
		}
		return id
	}
	userA := getUser("RES012_USER_A_ID")
	userB := getUser("RES012_USER_B_ID")
	if userA == userB {
		t.Fatal("usuarios A y B deben ser diferentes")
	}
	var adminID, activityID int
	if err := database.DB.QueryRowContext(ctx, `
        SELECT id FROM public.users
        WHERE lower(email) = 'admin@poliredi.local'
          AND is_admin = true AND is_blocked = false
        LIMIT 1
    `).Scan(&adminID); err != nil {
		t.Fatalf("administrador: %v", err)
	}
	if err := database.DB.QueryRowContext(ctx, `
        SELECT id FROM public.activities
        WHERE name = 'Fútbol' AND is_active = true LIMIT 1
    `).Scan(&activityID); err != nil {
		t.Fatalf("actividad: %v", err)
	}

	original, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}
	publish := func(prev models.ReservationPolicy, window, frequency int) models.ReservationPolicy {
		t.Helper()
		groups := append([]models.PolicyGroupResource{}, prev.GroupResources...)
		req := models.PublishReservationPolicyRequest{
			ExpectedPolicyID:            prev.ID,
			ReservableWindowDays:        window,
			RequestFrequencyDays:        frequency,
			ConfirmationDeadlineMinutes: prev.ConfirmationDeadlineMinutes,
			MinimumParticipants:         prev.MinimumParticipants,
			OpeningMinute:               prev.OpeningMinute,
			ClosingMinute:               prev.ClosingMinute,
			SlotIntervalMinutes:         prev.SlotIntervalMinutes,
			AllowedDurations:            append([]int{}, prev.AllowedDurations...),
			ResourceIDs:                 append([]int{}, prev.ResourceIDs...),
			GroupResources:              &groups,
		}
		key := fmt.Sprintf("res012-boundary-%d-%d", prev.ID, time.Now().UnixNano())
		p, replayed, err := PublishReservationPolicy(req, adminID, key)
		if err != nil || replayed || p.ID == prev.ID ||
			p.ReservableWindowDays != window || p.RequestFrequencyDays != frequency {
			t.Fatalf("publicacion de politica %d/%d: %+v, replay=%v, err=%v",
				window, frequency, p, replayed, err)
		}
		return p
	}

	// A: ventana de 14 dias para aislar la frecuencia de 7 dias.
	a := publish(original, 14, 7)
	resourceID := 0
	for _, g := range a.GroupResources {
		for _, id := range a.ResourceIDs {
			if g.ResourceID == id {
				resourceID = id
				break
			}
		}
		if resourceID != 0 {
			break
		}
	}
	if resourceID == 0 || a.SlotIntervalMinutes <= 0 {
		t.Fatal("politica A sin recurso grupal o intervalo valido")
	}
	durationOK := false
	for _, duration := range a.AllowedDurations {
		if duration == 60 {
			durationOK = true
		}
	}
	if !durationOK {
		t.Fatal("se requiere duracion de 60 minutos")
	}
	slot := a.SlotIntervalMinutes
	firstMinute := ((a.OpeningMinute + slot - 1) / slot) * slot
	if firstMinute+60 > a.ClosingMinute {
		t.Fatal("no hay hora utilizable en politica A")
	}

	zone := businessclock.Location()
	actualNow := businessclock.Now()
	today := time.Date(actualNow.Year(), actualNow.Month(), actualNow.Day(), 0, 0, 0, 0, zone)
	request := func(userID int, date time.Time, minute int) models.Reservation {
		start := time.Date(date.Year(), date.Month(), date.Day(),
			minute/60, minute%60, 0, 0, zone)
		return models.Reservation{
			UserID:          userID,
			ResourceID:      resourceID,
			ActivityID:      &activityID,
			StartTime:       start,
			DurationMinutes: 60,
			Status:          models.ReservationStatusConfirmed,
		}
	}

	var first models.Reservation
	var lastErr error
firstSlot:
	for day := 1; day <= 6; day++ {
		date := today.AddDate(0, 0, day)
		for minute := firstMinute; minute+60 <= a.ClosingMinute; minute += slot {
			first, err = CreateReservation(request(userA, date, minute))
			if err == nil {
				break firstSlot
			}
			lastErr = err
		}
	}
	if first.ID <= 0 {
		t.Fatalf("no se pudo crear reserva A: %v", lastErr)
	}
	createdAt, days, err := repositories.GetLatestConsumingReservation(userA)
	if err != nil || days != 7 {
		t.Fatalf("frecuencia historica A: days=%d err=%v", days, err)
	}
	boundary := reservationrules.NextRequestDate(createdAt, days, zone)
	before := boundary.AddDate(0, 0, -1).Add(12 * time.Hour)
	atBoundary := boundary // medianoche del primer dia permitido

	attempt := func(r models.Reservation, now time.Time) (models.Reservation, error) {
		return repositories.AddReservationWithPolicyAt(r, now,
			func(policy models.ReservationPolicy) error {
				return validateReservationPolicySnapshot(r, now, policy)
			})
	}
	var accepted models.Reservation
	lastErr = nil
	// Mismo candidato: dia previo RECHAZADO; inicio del dia siguiente ACEPTADO.
	// Si hay un bloqueo/solapamiento real en una hora, buscar la siguiente.
	for minute := firstMinute; minute+60 <= a.ClosingMinute; minute += slot {
		candidate := request(userA, boundary.AddDate(0, 0, 1), minute)
		_, err = attempt(candidate, before)
		var frequencyErr repositories.RequestFrequencyError
		if !errors.As(err, &frequencyErr) || !frequencyErr.NextDate.Equal(boundary) {
			t.Fatalf("dia anterior: se esperaba frecuencia %s; recibido %v", boundary, err)
		}
		accepted, err = attempt(candidate, atBoundary)
		if err == nil {
			break
		}
		lastErr = err
	}
	if accepted.ID <= 0 || accepted.ID == first.ID {
		t.Fatalf("dia permitido no creo nueva reserva: %v", lastErr)
	}
	t.Log("PASS: dia anterior rechazado por frecuencia A")
	t.Log("PASS: primer dia permitido aceptado por frecuencia A")

	// B: DIEZ dias de ventana y DIEZ de frecuencia.
	b := publish(a, 10, 10)
	policyID := func(reservationID int) int {
		t.Helper()
		var id int
		if err := database.DB.QueryRowContext(ctx,
			"SELECT policy_id FROM public.reservations WHERE id=$1",
			reservationID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	if policyID(first.ID) != a.ID || policyID(accepted.ID) != a.ID {
		t.Fatal("la politica B reinterpreto las reservas historicas de A")
	}
	var oldFrequency int
	if err := database.DB.QueryRowContext(ctx, `
        SELECT p.request_frequency_days
        FROM public.reservations r
        JOIN public.reservation_policies p ON p.id = r.policy_id
        WHERE r.id = $1
    `, first.ID).Scan(&oldFrequency); err != nil || oldFrequency != 7 {
		t.Fatalf("frecuencia historica A alterada: %d, err=%v", oldFrequency, err)
	}
	// Verificar tambien los limites de la politica B publicada.
	for _, tc := range []struct {
		offset  int
		allowed bool
	}{
		{9, true}, {10, false},
	} {
		r := request(userB, today.AddDate(0, 0, tc.offset), firstMinute)
		err := validateReservationPolicySnapshot(r, actualNow, b)
		if (err == nil) != tc.allowed {
			t.Fatalf("ventana B: offset=%d allowed=%v err=%v", tc.offset, tc.allowed, err)
		}
	}
	var second models.Reservation
	lastErr = nil
secondSlot:
	for day := 1; day <= 5; day++ {
		date := today.AddDate(0, 0, day)
		for minute := firstMinute; minute+60 <= b.ClosingMinute; minute += slot {
			second, err = CreateReservation(request(userB, date, minute))
			if err == nil {
				break secondSlot
			}
			lastErr = err
		}
	}
	if second.ID <= 0 {
		t.Fatalf("no se pudo crear reserva B: %v", lastErr)
	}
	if policyID(second.ID) != b.ID {
		t.Fatal("reserva nueva no vinculada a politica B")
	}
	_, newFrequency, err := repositories.GetLatestConsumingReservation(userB)
	if err != nil || newFrequency != 10 {
		t.Fatalf("frecuencia nueva B: %d, err=%v", newFrequency, err)
	}
	t.Log("PASS: A historica mantiene 7 dias y policy_id A")
	t.Log("PASS: B nueva tiene ventana y frecuencia de 10 dias")
	t.Log("RES012-FREQUENCY-BOUNDARY-PG16-PASS")
}

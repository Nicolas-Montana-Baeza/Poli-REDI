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

func TestRES012FrequencyPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero exclusivo")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Path != "/poliredi" {
		t.Fatal("conexion no autorizada para esta prueba")
	}

	if err := businessclock.Configure("America/Santiago"); err != nil {
		t.Fatal(err)
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	db := database.DB
	ctx, cancel := context.WithTimeout(
		context.Background(), 90*time.Second,
	)
	defer cancel()

	var guard string
	err = db.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&guard)

	if err != nil || guard == "" ||
		guard != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("base de datos efimera no verificada")
	}

	policy, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	if policy.RequestFrequencyDays <= 0 ||
		policy.ReservableWindowDays < 2 {
		t.Fatal("politica temporal del fixture invalida")
	}

	duration := 0
	for _, value := range policy.AllowedDurations {
		if value == 60 {
			duration = value
			break
		}
	}
	if duration == 0 {
		t.Fatal("fixture sin duracion de 60 minutos")
	}

	resourceID := 0
	for _, group := range policy.GroupResources {
		for _, id := range policy.ResourceIDs {
			if id == group.ResourceID {
				resourceID = id
				break
			}
		}
		if resourceID != 0 {
			break
		}
	}

	if resourceID == 0 {
		t.Fatal("politica sin recurso grupal habilitado")
	}

	var activityID int
	err = db.QueryRowContext(ctx, `
		SELECT id
		FROM public.activities
		WHERE name = 'Fútbol'
		  AND is_active = true
		LIMIT 1
	`).Scan(&activityID)

	if err != nil {
		t.Fatalf("actividad del fixture: %v", err)
	}

	userA, err := strconv.Atoi(os.Getenv("RES012_USER_A_ID"))
	if err != nil || userA <= 0 {
		t.Fatal("ID de usuario A inválido")
	}

	userB, err := strconv.Atoi(os.Getenv("RES012_USER_B_ID"))
	if err != nil || userB <= 0 || userB == userA {
		t.Fatal("ID de usuario B inválido")
	}

	request := func(userID int, start time.Time) models.Reservation {
		return models.Reservation{
			UserID:          userID,
			ResourceID:      resourceID,
			ActivityID:      &activityID,
			StartTime:       start,
			DurationMinutes: duration,
		}
	}

	// Busca una hora utilizable según la política real.
	// No crea recursos ni modifica la política vigente.
	createAtAvailableSlot := func(
		userID int, excluded map[int64]bool,
	) (models.Reservation, error) {
		now := businessclock.Now()
		today := time.Date(
			now.Year(), now.Month(), now.Day(),
			0, 0, 0, 0, businessclock.Location(),
		)

		lastError := error(nil)
		slot := policy.SlotIntervalMinutes

		if slot <= 0 {
			return models.Reservation{},
				fmt.Errorf("intervalo de politica invalido")
		}

		maxDay := policy.ReservableWindowDays - 1
		if maxDay > 5 {
			maxDay = 5
		}

		for day := 1; day <= maxDay; day++ {
			date := today.AddDate(0, 0, day)

			for minute := policy.OpeningMinute; minute+duration <= policy.ClosingMinute; minute += slot {

				start := time.Date(
					date.Year(), date.Month(), date.Day(),
					minute/60, minute%60,
					0, 0, businessclock.Location(),
				)

				if excluded[start.Unix()] {
					continue
				}

				result, err := CreateReservation(
					request(userID, start),
				)

				if err == nil {
					return result, nil
				}

				lastError = err
			}
		}

		return models.Reservation{}, fmt.Errorf(
			"no se encontro horario disponible: %v",
			lastError,
		)
	}

	// 1. Solicitud grupal PENDING.
	first, err := createAtAvailableSlot(
		userA, map[int64]bool{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.Status != models.ReservationStatusPending {
		t.Fatalf(
			"se esperaba PENDING, recibido %q",
			first.Status,
		)
	}
	t.Log("PASS: solicitud PENDING creada")

	// 2. El usuario A no puede consumir otra oportunidad.
	_, err = CreateReservation(
		request(userA, first.StartTime),
	)

	var frequency repositories.RequestFrequencyError
	if !errors.As(err, &frequency) {
		t.Fatalf(
			"segunda solicitud no rechazada por frecuencia: %v",
			err,
		)
	}
	t.Log("PASS: PENDING consume frecuencia")

	// 3. La fecha de rechazo utiliza created_at y la
	// política histórica referenciada por la reserva.
	createdAt, frequencyDays, err :=
		repositories.GetLatestConsumingReservation(userA)

	if err != nil {
		t.Fatal(err)
	}

	if frequencyDays != policy.RequestFrequencyDays {
		t.Fatalf(
			"frecuencia inesperada: %d != %d",
			frequencyDays, policy.RequestFrequencyDays,
		)
	}

	expected := reservationrules.NextRequestDate(
		createdAt, frequencyDays,
		businessclock.Location(),
	)

	if !frequency.NextDate.Equal(expected) {
		t.Fatalf(
			"proxima fecha: %s; esperada: %s",
			frequency.NextDate, expected,
		)
	}
	t.Log("PASS: fecha de rechazo en America/Santiago")

	// 4. Otro usuario puede reservar de forma independiente.
	second, err := createAtAvailableSlot(
		userB,
		map[int64]bool{first.StartTime.Unix(): true},
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("PASS: frecuencia independiente por usuario")

	// 5. Cancelar mediante el servicio de aplicación.
	// No se utiliza un UPDATE SQL privilegiado.
	cancelled, err := CancelReservation(
		first.ID,
		models.LocalAuthUser{
			ID:      userA,
			IsAdmin: true,
		},
	)
	if err != nil {
		t.Fatalf("cancelación del servicio: %v", err)
	}

	if cancelled.Status != "CANCELLED" {
		t.Fatalf(
			"estado tras cancelar: %q",
			cancelled.Status,
		)
	}

	// Reutilizamos la hora de A, liberada al cancelar.
	recreated, err := CreateReservation(
		request(userA, first.StartTime),
	)
	if err != nil {
		t.Fatalf(
			"cancelacion no libera frecuencia: %v",
			err,
		)
	}

	if recreated.ID == first.ID {
		t.Fatal("no se creo una solicitud nueva")
	}

	if recreated.UserID != userA ||
		second.UserID != userB {
		t.Fatal("propietarios de las reservas incorrectos")
	}

	t.Log("PASS: CANCELLED libera oportunidad")
	t.Log("PASS: usuarios distintos no comparten frecuencia")
	t.Log("RES012-POSTGRES-FREQUENCY-PASS")
}

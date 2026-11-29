//go:build integration

package services

import (
	"context"
	"database/sql"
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
)

func TestQA001CreateGuardsPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efímero")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/poliredi" ||
		u.User == nil ||
		u.User.Username() != "poliredi_app" {
		t.Fatal("conexión no autorizada")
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

	var nonce string
	err = database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&nonce)

	if err != nil || nonce == "" ||
		nonce != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("identidad del entorno efímero no verificada")
	}

	parseID := func(name string) int {
		t.Helper()
		id, err := strconv.Atoi(os.Getenv(name))
		if err != nil || id <= 0 {
			t.Fatalf("ID inválido: %s", name)
		}
		return id
	}

	userA := parseID("RES012_USER_A_ID")
	userB := parseID("RES012_USER_B_ID")
	resourceID := parseID("RES012_RACE_RESOURCE_ID")

	if userA == userB {
		t.Fatal("se requieren usuarios diferentes")
	}

	policy, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	group := false
	for _, item := range policy.GroupResources {
		if item.ResourceID == resourceID {
			group = true
		}
	}
	if !group || policy.ReservableWindowDays < 2 ||
		policy.SlotIntervalMinutes <= 0 {
		t.Fatal("política grupal incompatible")
	}

	duration := 60
	allowed := false
	for _, value := range policy.AllowedDurations {
		if value == duration {
			allowed = true
		}
	}
	if !allowed {
		t.Fatal("duración de 60 minutos no permitida")
	}

	var activityID int
	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM activities
		WHERE name = 'Fútbol' AND is_active = true
		LIMIT 1
	`).Scan(&activityID)
	if err != nil {
		t.Fatal(err)
	}

	request := func(user, resource int, at time.Time) models.Reservation {
		return models.Reservation{
			UserID:          user,
			ResourceID:      resource,
			ActivityID:      &activityID,
			StartTime:       at,
			DurationMinutes: duration,
			Status:          models.ReservationStatusCancelled,
		}
	}

	now := businessclock.Now()
	today := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, businessclock.Location(),
	)

	var first models.Reservation
	var lastErr error
	found := false

	maxDay := policy.ReservableWindowDays - 1
	if maxDay > 5 {
		maxDay = 5
	}

	for day := 1; day <= maxDay && !found; day++ {
		date := today.AddDate(0, 0, day)
		for minute := policy.OpeningMinute; minute+duration <= policy.ClosingMinute; minute += policy.SlotIntervalMinutes {

			start := time.Date(
				date.Year(), date.Month(), date.Day(),
				minute/60, minute%60,
				0, 0, businessclock.Location(),
			)

			first, lastErr = CreateReservation(
				request(userA, resourceID, start),
			)
			if lastErr == nil {
				found = true
				break
			}
		}
	}

	if !found {
		t.Fatalf("sin horario disponible: %v", lastErr)
	}

	t.Run("creación válida con estado del servidor", func(t *testing.T) {
		if first.ID <= 0 ||
			first.UserID != userA ||
			first.Status != models.ReservationStatusPending {
			t.Fatalf("reserva inesperada: %+v", first)
		}
	})

	count := func(user int) int {
		t.Helper()
		var total int
		err := database.DB.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM reservations
			WHERE user_id = $1
			  AND resource_id = $2
			  AND start_time = $3
			  AND status IN ('PENDING', 'CONFIRMED')
		`, user, resourceID, first.StartTime).Scan(&total)
		if err != nil {
			t.Fatal(err)
		}
		return total
	}

	t.Run("otro usuario no puede solapar reserva", func(t *testing.T) {
		_, err := CreateReservation(
			request(userB, resourceID, first.StartTime),
		)

		if err == nil ||
			!strings.Contains(err.Error(), "reservado") {
			t.Fatalf("conflicto no rechazado: %v", err)
		}
		if count(userA) != 1 || count(userB) != 0 {
			t.Fatal("el conflicto alteró la persistencia")
		}
	})

	t.Run("usuario inexistente rechazado", func(t *testing.T) {
		_, err := CreateReservation(
			request(2147483647, resourceID, first.StartTime),
		)
		if err == nil {
			t.Fatal("se aceptó un usuario inexistente")
		}
		if count(userA) != 1 {
			t.Fatal("el rechazo alteró la reserva válida")
		}
	})

	t.Run("recurso inexistente rechazado", func(t *testing.T) {
		_, err := CreateReservation(
			request(userB, 2147483647, first.StartTime),
		)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("error esperado de recurso inexistente: %v", err)
		}
		if count(userB) != 0 {
			t.Fatal("se persistió una solicitud inválida")
		}
	})

	t.Log("QA001-CREATION-GUARDS-PG16-PASS")
}

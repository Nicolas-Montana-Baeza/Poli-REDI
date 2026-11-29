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

func TestQA001CancelAuthorizationPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES012_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efímero")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u == nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/poliredi" ||
		u.User == nil ||
		u.User.Username() != "poliredi_app" {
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

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	var nonce string
	err = database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&nonce)
	if err != nil || nonce == "" ||
		nonce != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("guarda efímera no verificada")
	}

	var version string
	if err := database.DB.QueryRowContext(
		ctx, "SHOW server_version_num",
	).Scan(&version); err != nil ||
		!strings.HasPrefix(version, "16") {
		t.Fatalf("PostgreSQL 16 obligatorio: %q, %v", version, err)
	}

	parseID := func(name string) int {
		t.Helper()
		id, err := strconv.Atoi(os.Getenv(name))
		if err != nil || id <= 0 {
			t.Fatalf("identificador inválido: %s", name)
		}
		return id
	}

	ownerID := parseID("RES012_USER_A_ID")
	otherID := parseID("RES012_USER_B_ID")
	resourceID := parseID("RES012_RACE_RESOURCE_ID")

	if ownerID == otherID {
		t.Fatal("los actores de prueba deben ser distintos")
	}

	var policyID, opening, closing, window int
	err = database.DB.QueryRowContext(ctx, `
		SELECT id, opening_minute, closing_minute,
		       reservable_window_days
		FROM reservation_policies
		WHERE is_published = true
		  AND effective_from <= CURRENT_TIMESTAMP
		  AND (effective_to IS NULL
		       OR effective_to > CURRENT_TIMESTAMP)
		ORDER BY effective_from DESC, id DESC
		LIMIT 1
	`).Scan(&policyID, &opening, &closing, &window)
	if err != nil {
		t.Fatal(err)
	}

	var durationAllowed bool
	err = database.DB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM reservation_policy_durations
			WHERE policy_id = $1 AND duration_minutes = 60
		)
	`, policyID).Scan(&durationAllowed)
	if err != nil || !durationAllowed ||
		window < 2 || opening+360 > closing {
		t.Fatal("política incompatible con los escenarios")
	}

	now := businessclock.Now()
	tomorrow := now.AddDate(0, 0, 1)
	start := time.Date(
		tomorrow.Year(), tomorrow.Month(), tomorrow.Day(),
		opening/60, opening%60, 0, 0,
		businessclock.Location(),
	)

	create := func(offset int, status string) (int, time.Time) {
		t.Helper()
		at := start.Add(time.Duration(offset) * time.Minute)
		var id int
		err := database.DB.QueryRowContext(ctx, `
			INSERT INTO reservations (
				policy_id, user_id, resource_id,
				start_time, end_time,
				duration_minutes, status
			)
			VALUES ($1, $2, $3, $4, $5, 60, $6)
			RETURNING id
		`, policyID, ownerID, resourceID,
			at, at.Add(time.Hour), status,
		).Scan(&id)
		if err != nil {
			t.Fatalf("crear fixture %s: %v", status, err)
		}
		return id, at
	}

	statusOf := func(id int) string {
		t.Helper()
		var status string
		if err := database.DB.QueryRowContext(ctx,
			"SELECT status FROM reservations WHERE id = $1", id,
		).Scan(&status); err != nil {
			t.Fatal(err)
		}
		return status
	}

	owner := models.LocalAuthUser{ID: ownerID}
	other := models.LocalAuthUser{ID: otherID}
	admin := models.LocalAuthUser{ID: otherID, IsAdmin: true}

	id, _ := create(0, models.ReservationStatusConfirmed)

	t.Run("usuario ajeno rechazado", func(t *testing.T) {
		_, err := cancelReservationAt(id, other, now)
		if err == nil || !strings.Contains(err.Error(), "permisos") {
			t.Fatalf("rechazo esperado: %v", err)
		}
		if statusOf(id) != models.ReservationStatusConfirmed {
			t.Fatal("cancelación ajena modificó el estado")
		}
	})

	t.Run("propietario cancela", func(t *testing.T) {
		r, err := cancelReservationAt(id, owner, now)
		if err != nil || r.Status != models.ReservationStatusCancelled {
			t.Fatalf("cancelación propia: %+v, %v", r, err)
		}
		if statusOf(id) != models.ReservationStatusCancelled {
			t.Fatal("cancelación propia no persistida")
		}
	})

	t.Run("cancelación duplicada rechazada", func(t *testing.T) {
		_, err := cancelReservationAt(id, owner, now)
		if !errors.Is(err, repositories.ErrReservationNotCancellable) {
			t.Fatalf("rechazo duplicado esperado: %v", err)
		}
		if statusOf(id) != models.ReservationStatusCancelled {
			t.Fatal("estado alterado tras duplicación")
		}
	})

	adminID, _ := create(60, models.ReservationStatusConfirmed)

	t.Run("administrador cancela ajena", func(t *testing.T) {
		r, err := cancelReservationAt(adminID, admin, now)
		if err != nil || r.Status != models.ReservationStatusCancelled {
			t.Fatalf("cancelación administrativa: %+v, %v", r, err)
		}
		if statusOf(adminID) != models.ReservationStatusCancelled {
			t.Fatal("cancelación administrativa no persistida")
		}
	})

	t.Run("reserva inexistente", func(t *testing.T) {
		_, err := cancelReservationAt(2147483647, owner, now)
		if !errors.Is(err, ErrReservationNotFound) {
			t.Fatalf("reserva inexistente: %v", err)
		}
	})

	finalID, finalStart := create(
		120, models.ReservationStatusConfirmed,
	)

	t.Run("reserva finalizada rechazada", func(t *testing.T) {
		_, err := cancelReservationAt(
			finalID, owner, finalStart.Add(time.Hour),
		)
		if !errors.Is(err, repositories.ErrReservationFinalized) {
			t.Fatalf("reserva finalizada: %v", err)
		}
		if statusOf(finalID) != models.ReservationStatusConfirmed {
			t.Fatal("reserva finalizada fue modificada")
		}
	})

	rejectedID, _ := create(180, models.ReservationStatusRejected)

	t.Run("estado terminal rechazado", func(t *testing.T) {
		_, err := cancelReservationAt(rejectedID, owner, now)
		if !errors.Is(err, repositories.ErrReservationNotCancellable) {
			t.Fatalf("estado terminal: %v", err)
		}
		if statusOf(rejectedID) != models.ReservationStatusRejected {
			t.Fatal("reserva rechazada fue modificada")
		}
	})

	t.Log("QA001-CANCELLATION-AUTHORIZATION-PG16-PASS")
}

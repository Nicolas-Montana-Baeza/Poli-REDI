//go:build integration

package services

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
)

func TestQA001EligibilityPostgresIntegration(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var nonce string
	if err := database.DB.QueryRowContext(ctx,
		"SELECT nonce FROM public.res012_ephemeral_test_guard",
	).Scan(&nonce); err != nil ||
		nonce == "" ||
		nonce != os.Getenv("RES012_EPHEMERAL_GUARD") {
		t.Fatal("identidad efímera no verificada")
	}

	var version int
	if err := database.DB.QueryRowContext(ctx,
		"SELECT current_setting('server_version_num')::integer",
	).Scan(&version); err != nil || version < 160000 || version >= 170000 {
		t.Fatal("PostgreSQL 16 obligatorio")
	}

	user := func(email string) int {
		t.Helper()
		var id int
		err := database.DB.QueryRowContext(ctx,
			"SELECT id FROM users WHERE email = $1",
			email,
		).Scan(&id)
		if err != nil || id <= 0 {
			t.Fatalf("usuario %q: %v", email, err)
		}
		return id
	}

	normal := user("usuario@poliredi.local")
	blocked := user("bloqueado@poliredi.local")
	noRUT := user("qa001.sinrut@example.invalid")
	admin := user("admin@poliredi.local")

	policy, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	durationAllowed := false
	for _, d := range policy.AllowedDurations {
		if d == 60 {
			durationAllowed = true
		}
	}
	if !durationAllowed ||
		policy.ReservableWindowDays < 2 ||
		policy.SlotIntervalMinutes <= 0 ||
		policy.OpeningMinute+60 > policy.ClosingMinute {
		t.Fatal("política incompatible")
	}

	var venueID int
	if err := database.DB.QueryRowContext(ctx,
		"SELECT id FROM venues WHERE is_active = true ORDER BY id LIMIT 1",
	).Scan(&venueID); err != nil {
		t.Fatal(err)
	}

	createResource := func(label, mode string, active bool) int {
		t.Helper()
		var id int
		err := database.DB.QueryRowContext(ctx, `
			INSERT INTO resources (
				venue_id, name, type,
				reservation_mode, capacity, is_active
			)
			VALUES ($1, $2, 'QA001', $3, 20, $4)
			RETURNING id
		`, venueID, "QA001 "+label, mode, active).Scan(&id)
		if err != nil {
			t.Fatalf("crear recurso %s: %v", label, err)
		}

		_, err = database.DB.ExecContext(ctx, `
			INSERT INTO reservation_policy_resources (
				policy_id, resource_id
			)
			VALUES ($1, $2)
		`, policy.ID, id)
		if err != nil {
			t.Fatalf("asociar recurso %s: %v", label, err)
		}
		return id
	}

	reservable := createResource("Reservable", "RESERVABLE", true)
	inactive := createResource("Inactivo", "RESERVABLE", false)
	informative := createResource("Informativo", "INFORMATIVE", true)
	adminOnly := createResource("AdminOnly", "ADMIN_ONLY", true)

	now := businessclock.Now()
	next := now.AddDate(0, 0, 1)
	start := time.Date(
		next.Year(), next.Month(), next.Day(),
		policy.OpeningMinute/60, policy.OpeningMinute%60,
		0, 0, businessclock.Location(),
	)

	request := func(userID, resourceID int) models.Reservation {
		return models.Reservation{
			UserID:          userID,
			ResourceID:      resourceID,
			StartTime:       start,
			DurationMinutes: 60,
		}
	}

	count := func(resourceID int) int {
		t.Helper()
		var n int
		if err := database.DB.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM reservations
			WHERE resource_id = $1
		`, resourceID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	cases := []struct {
		name       string
		userID     int
		resourceID int
		errorText  string
	}{
		{"usuario normal sin RUT", noRUT, reservable, "bloqueado o no tiene RUT"},
		{"usuario bloqueado", blocked, reservable, "bloqueado o no tiene RUT"},
		{"recurso inactivo", normal, inactive, ""},
		{"recurso informativo", normal, informative, ""},
		{"recurso solo admin para usuario normal", normal, adminOnly, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := count(tc.resourceID)
			_, err := CreateReservation(request(tc.userID, tc.resourceID))
			if err == nil {
				t.Fatal("solicitud inválida fue aceptada")
			}
			if tc.errorText != "" &&
				!strings.Contains(err.Error(), tc.errorText) {
				t.Fatalf("error inesperado: %v", err)
			}
			if count(tc.resourceID) != before {
				t.Fatal("solicitud rechazada alteró persistencia")
			}
		})
	}

	_, err = database.DB.ExecContext(ctx, `
		INSERT INTO availability_blocks (
			resource_id, created_by_user_id,
			block_type, reason,
			start_time, end_time, is_active
		)
		VALUES (
			$1, $2, 'ADMINISTRATIVE', 'QA001 prueba',
			$3, $4, true
		)
	`, reservable, admin, start, start.Add(time.Hour))
	if err != nil {
		t.Fatalf("crear bloqueo de prueba: %v", err)
	}

	t.Run("reserva cruza bloqueo", func(t *testing.T) {
		before := count(reservable)
		_, err := CreateReservation(request(normal, reservable))
		if err == nil || !strings.Contains(
			err.Error(), "bloqueado en ese horario",
		) {
			t.Fatalf("bloqueo no aplicado: %v", err)
		}
		if count(reservable) != before {
			t.Fatal("reserva persistida pese al bloqueo")
		}
	})

	t.Log("QA001-ELIGIBILITY-PG16-PASS")
}

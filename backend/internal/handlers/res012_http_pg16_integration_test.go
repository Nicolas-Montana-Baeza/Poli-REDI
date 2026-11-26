//go:build integration

package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/services"
)

func TestRES012AuthenticatedHTTPPostgresIntegration(t *testing.T) {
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
		t.Fatal("guardia efimera invalida")
	}

	var userID, activityID int

	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM public.users
		WHERE email = 'res012-http@example.invalid'
		  AND is_admin = true
		  AND is_blocked = false
	`).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}

	err = database.DB.QueryRowContext(ctx, `
		SELECT id FROM public.activities
		WHERE name = 'Fútbol'
		  AND is_active = true
		LIMIT 1
	`).Scan(&activityID)
	if err != nil {
		t.Fatal(err)
	}

	policy, err := services.GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	resourceID := 0
	for _, group := range policy.GroupResources {
		for _, allowed := range policy.ResourceIDs {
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
		t.Fatal("fixture sin recurso grupal")
	}

	allowedDuration := false
	for _, duration := range policy.AllowedDurations {
		if duration == 60 {
			allowedDuration = true
		}
	}

	if !allowedDuration ||
		policy.ReservableWindowDays < 2 ||
		policy.SlotIntervalMinutes <= 0 {
		t.Fatal("politica incompatible con el fixture")
	}

	app := fiber.New()

	// Inyecta el mismo LocalAuthUser que entrega el middleware.
	// Esta prueba cubre handler + servicio + PostgreSQL;
	// no valida la firma de JWT ni la autenticacion Entra ID.
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("localUser", models.LocalAuthUser{
			ID:      userID,
			IsAdmin: true,
		})
		return c.Next()
	})

	app.Post("/reservations", CreateReservation)

	post := func(body string) (int, string) {
		t.Helper()

		req := httptest.NewRequest(
			http.MethodPost,
			"/reservations",
			strings.NewReader(body),
		)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		raw, err := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)
		if err != nil {
			t.Fatal(err)
		}

		return resp.StatusCode, string(raw)
	}

	requestBody := func(start time.Time, extra string) string {
		body := fmt.Sprintf(
			`{"resourceId":%d,"activityId":%d,`+
				`"startTime":%q,"durationMinutes":60`,
			resourceID, activityID,
			start.Format(time.RFC3339),
		)

		if extra != "" {
			body += "," + extra
		}
		return body + "}"
	}

	now := businessclock.Now()
	today := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, businessclock.Location(),
	)

	slot := policy.SlotIntervalMinutes
	firstMinute := ((policy.OpeningMinute + slot - 1) / slot) * slot

	maxDay := policy.ReservableWindowDays - 1
	if maxDay > 5 {
		maxDay = 5
	}

	// Elegimos un horario valido contra la BD real.
	var created models.Reservation
	var selected time.Time
	lastError := ""

search:
	for day := 1; day <= maxDay; day++ {
		date := today.AddDate(0, 0, day)

		for minute := firstMinute; minute+60 <= policy.ClosingMinute; minute += slot {

			start := time.Date(
				date.Year(), date.Month(), date.Day(),
				minute/60, minute%60,
				0, 0, businessclock.Location(),
			)

			code, response := post(requestBody(start, ""))

			if code == http.StatusCreated {
				if err := json.Unmarshal(
					[]byte(response), &created,
				); err != nil {
					t.Fatalf("JSON creacion: %v", err)
				}
				selected = start
				break search
			}

			if code != http.StatusBadRequest &&
				code != http.StatusConflict {
				t.Fatalf(
					"HTTP inesperado %d: %s",
					code, response,
				)
			}

			lastError = response
		}
	}

	if created.ID <= 0 {
		t.Fatalf(
			"no se creo reserva: %s",
			lastError,
		)
	}

	if created.UserID != userID {
		t.Fatalf(
			"identidad incorrecta: %d != %d",
			created.UserID, userID,
		)
	}

	if created.Status != models.ReservationStatusPending {
		t.Fatalf(
			"estado inicial incorrecto: %s",
			created.Status,
		)
	}

	if !created.StartTime.Equal(selected) {
		t.Fatalf(
			"hora alterada por API: %s != %s",
			created.StartTime, selected,
		)
	}

	t.Log("PASS: HTTP 201, identidad y PENDING correctos")
	t.Log("PASS: fecha API conserva el instante")

	// El servidor debe rechazar los campos adicionales
	// aun cuando exista una identidad autenticada.
	for _, extra := range []string{
		`"userId":999999`,
		`"status":"CONFIRMED"`,
	} {
		code, response := post(
			requestBody(selected, extra),
		)

		if code != http.StatusBadRequest ||
			!strings.Contains(
				response,
				"campos no permitidos",
			) {
			t.Fatalf(
				"campo manipulado aceptado: HTTP %d %s",
				code, response,
			)
		}
	}

	t.Log("PASS: HTTP rechaza userId y status manipulados")

	// Una segunda solicitud valida debe ser rechazada por
	// frecuencia, no por un error SQL expuesto.
	code, response := post(requestBody(selected, ""))

	if code != http.StatusBadRequest {
		t.Fatalf(
			"segunda solicitud: HTTP %d %s",
			code, response,
		)
	}

	var createdAt time.Time
	var frequencyDays int

	err = database.DB.QueryRowContext(ctx, `
		SELECT r.created_at, p.request_frequency_days
		FROM public.reservations r
		JOIN public.reservation_policies p
		  ON p.id = r.policy_id
		WHERE r.id = $1
	`, created.ID).Scan(
		&createdAt, &frequencyDays,
	)
	if err != nil {
		t.Fatal(err)
	}

	createdLocal := createdAt.In(businessclock.Location())
	createdDate := time.Date(
		createdLocal.Year(),
		createdLocal.Month(),
		createdLocal.Day(),
		0, 0, 0, 0,
		businessclock.Location(),
	)

	expectedNext := createdDate.AddDate(
		0, 0, frequencyDays,
	).Format("2006-01-02")

	if !strings.Contains(
		response,
		"proxima fecha permitida: "+expectedNext,
	) {
		t.Fatalf(
			"fecha permitida incorrecta: %s; esperaba %s",
			response, expectedNext,
		)
	}

	t.Log("PASS: HTTP 400 por frecuencia semanal")
	t.Log("PASS: fecha permitida en America/Santiago")
	t.Log("RES012-HTTP-PG16-PASS")
}

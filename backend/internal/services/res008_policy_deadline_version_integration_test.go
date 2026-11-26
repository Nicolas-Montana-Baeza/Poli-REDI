package services

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
)

func TestRES008PolicyDeadlineVersionedIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero exclusivo")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Path != "/poliredi_res008_ephemeral" {
		t.Fatal("base de datos no efimera prohibida")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conectar PostgreSQL: %v", err)
	}
	defer database.Close()

	db := database.DB
	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	baseline, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatalf("politica original: %v", err)
	}

	if baseline.ConfirmationDeadlineMinutes != 60 {
		t.Fatalf(
			"plazo inicial inesperado: %d",
			baseline.ConfirmationDeadlineMinutes,
		)
	}

	var adminID, resourceID, activityID int

	if err := db.QueryRowContext(ctx, `
        SELECT id FROM users
        WHERE lower(email) = 'admin@poliredi.local'
    `).Scan(&adminID); err != nil {
		t.Fatalf("administrador del fixture: %v", err)
	}

	if err := db.QueryRowContext(ctx, `
        SELECT id FROM resources
        WHERE name = 'Cancha 1, Centro Deportivo'
          AND reservation_mode = 'RESERVABLE'
          AND is_active = true
    `).Scan(&resourceID); err != nil {
		t.Fatalf("recurso grupal: %v", err)
	}

	if err := db.QueryRowContext(ctx, `
        SELECT id FROM activities
        WHERE name = 'Fútbol' AND is_active = true
    `).Scan(&activityID); err != nil {
		t.Fatalf("actividad: %v", err)
	}

	isAllowed := false
	for _, id := range baseline.ResourceIDs {
		if id == resourceID {
			isAllowed = true
			break
		}
	}
	if !isAllowed {
		t.Fatal("recurso fuera de politica original")
	}

	isGroup := false
	for _, rule := range baseline.GroupResources {
		if rule.ResourceID == resourceID {
			isGroup = true
			break
		}
	}
	if !isGroup {
		t.Fatal("recurso no configurado como grupal")
	}

	hasDuration := false
	for _, duration := range baseline.AllowedDurations {
		if duration == 60 {
			hasDuration = true
		}
	}
	if !hasDuration {
		t.Fatal("duracion de 60 minutos no permitida")
	}

	stamp := time.Now().UnixNano()
	baseRUT := int(stamp%7000000) + 20000000

	var users [2]int
	reservationIDs := make([]int, 0, 2)

	// Esta prueba solo puede ejecutarse sobre la base efímera.
	// El runner elimina toda la base, incluida la nueva política.
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(), 15*time.Second,
		)
		defer cleanupCancel()

		for i := len(reservationIDs) - 1; i >= 0; i-- {
			id := reservationIDs[i]

			queries := []string{
				`DELETE FROM reservation_participant_audit
                 WHERE reservation_id = $1`,
				`DELETE FROM notifications
                 WHERE reservation_id = $1`,
				`DELETE FROM participants
                 WHERE reservation_id = $1`,
				`DELETE FROM reservations
                 WHERE id = $1`,
			}

			for _, query := range queries {
				if _, err := db.ExecContext(
					cleanupCtx, query, id,
				); err != nil {
					t.Errorf(
						"limpieza de reserva %d: %v",
						id, err,
					)
				}
			}
		}

		for _, id := range users {
			if id == 0 {
				continue
			}
			if _, err := db.ExecContext(
				cleanupCtx,
				`DELETE FROM users WHERE id = $1`,
				id,
			); err != nil {
				t.Errorf(
					"limpieza usuario %d: %v",
					id, err,
				)
			}
		}
	}()

	for i := range users {
		email := fmt.Sprintf(
			"res008.version.%d.%d@test.local",
			stamp, i,
		)
		rut := fmt.Sprintf(
			"%08d-%d", baseRUT+i, i%10,
		)

		if err := db.QueryRowContext(ctx, `
            INSERT INTO users (
                email, full_name, rut, is_admin, is_blocked
            )
            VALUES ($1, $2, $3, false, false)
            RETURNING id
        `,
			email,
			fmt.Sprintf("RES008 Version User %d", i),
			rut,
		).Scan(&users[i]); err != nil {
			t.Fatalf("crear usuario %d: %v", i, err)
		}
	}

	now := businessclock.Now()

	start := time.Date(
		now.Year(), now.Month(), now.Day(),
		20, 0, 0, 0, businessclock.Location(),
	).AddDate(0, 0, 1)

	makeReservation := func(
		userID int,
		startTime time.Time,
	) models.Reservation {
		t.Helper()

		created, err := CreateReservation(models.Reservation{
			UserID:          userID,
			ResourceID:      resourceID,
			ActivityID:      &activityID,
			StartTime:       startTime,
			DurationMinutes: 60,
		})
		if err != nil {
			t.Fatalf("crear reserva real: %v", err)
		}

		reservationIDs = append(
			reservationIDs, created.ID,
		)

		if created.Status != models.ReservationStatusPending ||
			!created.IsGroupReservation ||
			created.ParticipantCount != 1 {
			t.Fatalf(
				"reserva grupal inesperada: id=%d status=%s count=%d",
				created.ID,
				created.Status,
				created.ParticipantCount,
			)
		}

		return created
	}

	// Primera reserva, antes del cambio autorizado.
	oldReservation := makeReservation(users[0], start)

	if oldReservation.PolicyID != baseline.ID {
		t.Fatalf(
			"reserva original: politica=%d, esperada=%d",
			oldReservation.PolicyID,
			baseline.ID,
		)
	}

	// Publicación administrativa real: nueva política
	// de 90 minutos en lugar de 60.
	groupRules := append(
		[]models.PolicyGroupResource{},
		baseline.GroupResources...,
	)

	request := models.PublishReservationPolicyRequest{
		ExpectedPolicyID: baseline.ID,

		ReservableWindowDays:        baseline.ReservableWindowDays,
		RequestFrequencyDays:        baseline.RequestFrequencyDays,
		ConfirmationDeadlineMinutes: 90,
		MinimumParticipants:         baseline.MinimumParticipants,

		OpeningMinute:       baseline.OpeningMinute,
		ClosingMinute:       baseline.ClosingMinute,
		SlotIntervalMinutes: baseline.SlotIntervalMinutes,

		AllowedDurations: append(
			[]int{}, baseline.AllowedDurations...,
		),
		ResourceIDs: append(
			[]int{}, baseline.ResourceIDs...,
		),
		GroupResources: &groupRules,
	}

	key := fmt.Sprintf(
		"res008-policy-version-%d", stamp,
	)

	newPolicy, replayed, err := PublishReservationPolicy(
		request,
		adminID,
		key,
	)
	if err != nil {
		t.Fatalf(
			"publicar cambio autorizado del plazo: %v",
			err,
		)
	}

	if replayed ||
		newPolicy.ID == baseline.ID ||
		newPolicy.ConfirmationDeadlineMinutes != 90 {
		t.Fatalf(
			"version nueva incorrecta: id=%d plazo=%d replay=%v",
			newPolicy.ID,
			newPolicy.ConfirmationDeadlineMinutes,
			replayed,
		)
	}

	current, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatalf("obtener nueva politica: %v", err)
	}

	if current.ID != newPolicy.ID ||
		current.ConfirmationDeadlineMinutes != 90 {
		t.Fatal("la nueva politica no quedo vigente")
	}

	// Segunda reserva, creada tras la publicación.
	// Intervalo adyacente al anterior: sin solapamiento.
	newReservation := makeReservation(
		users[1],
		start.Add(time.Hour),
	)

	if newReservation.PolicyID != newPolicy.ID {
		t.Fatalf(
			"nueva reserva usa politica=%d, esperada=%d",
			newReservation.PolicyID,
			newPolicy.ID,
		)
	}

	// Confirmar versiones históricas realmente
	// persistidas en ambas reservas.
	var oldPolicyID, oldDeadline int
	var newPolicyID, newDeadline int

	query := `
        SELECT r.policy_id, p.confirmation_deadline_minutes
        FROM reservations r
        JOIN reservation_policies p ON p.id = r.policy_id
        WHERE r.id = $1
    `

	if err := db.QueryRowContext(
		ctx, query, oldReservation.ID,
	).Scan(
		&oldPolicyID, &oldDeadline,
	); err != nil {
		t.Fatal(err)
	}

	if err := db.QueryRowContext(
		ctx, query, newReservation.ID,
	).Scan(
		&newPolicyID, &newDeadline,
	); err != nil {
		t.Fatal(err)
	}

	if oldPolicyID != baseline.ID ||
		oldDeadline != 60 ||
		newPolicyID != newPolicy.ID ||
		newDeadline != 90 {
		t.Fatalf(
			"versiones incorrectas: anterior=%d/%d nueva=%d/%d",
			oldPolicyID, oldDeadline,
			newPolicyID, newDeadline,
		)
	}

	oldDeadlineAt := oldReservation.StartTime.Add(
		-time.Duration(oldDeadline) * time.Minute,
	)
	newDeadlineAt := newReservation.StartTime.Add(
		-time.Duration(newDeadline) * time.Minute,
	)

	if !oldDeadlineAt.Equal(
		oldReservation.StartTime.Add(-time.Hour),
	) || !newDeadlineAt.Equal(
		newReservation.StartTime.Add(-90*time.Minute),
	) {
		t.Fatal("el deadline no corresponde a la version")
	}

	t.Logf(
		"RES008-11-PASS: reserva anterior politica=%d plazo=60; "+
			"reserva nueva politica=%d plazo=90; ambas PENDING",
		oldPolicyID,
		newPolicyID,
	)
}

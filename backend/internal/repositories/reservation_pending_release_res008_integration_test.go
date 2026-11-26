package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
	"poli-redi-api/internal/reservationrules"
)

func TestRES008PendingOccupancyAndReleaseIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL RES008 aislado")
	}

	databaseURL, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}

	host := databaseURL.Hostname()
	if host != "127.0.0.1" && host != "localhost" {
		t.Fatal("base remota prohibida")
	}
	if databaseURL.Path != "/poliredi_res008_ephemeral" {
		t.Fatal("nombre de base no efimera")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conectar PostgreSQL: %v", err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	var policyID, resourceID, activityID int
	var capacity, minimum, deadlineMinutes int
	var openingMinute, closingMinute, slotInterval int

	err = database.DB.QueryRowContext(ctx, `
        SELECT
            p.id,
            r.id,
            r.capacity,
            gr.minimum_participants,
            p.confirmation_deadline_minutes,
            p.opening_minute,
            p.closing_minute,
            p.slot_interval_minutes
        FROM reservation_policies p
        JOIN reservation_policy_group_resources gr
            ON gr.policy_id = p.id
        JOIN resources r
            ON r.id = gr.resource_id
        WHERE p.idempotency_key = 'mvp2-group-resource-rules-v1'
          AND p.is_published = true
          AND r.name = 'Cancha 1, Centro Deportivo'
          AND r.reservation_mode = 'RESERVABLE'
    `).Scan(
		&policyID, &resourceID, &capacity,
		&minimum, &deadlineMinutes,
		&openingMinute, &closingMinute, &slotInterval,
	)

	if err != nil {
		t.Fatalf("leer recurso y politica: %v", err)
	}

	if capacity != 22 || minimum != 10 ||
		deadlineMinutes != 60 ||
		slotInterval <= 0 {
		t.Fatalf(
			"configuracion inesperada: capacidad=%d minimo=%d plazo=%d paso=%d",
			capacity, minimum, deadlineMinutes, slotInterval,
		)
	}

	// Dos franjas consecutivas: 20:00 y 21:00.
	if openingMinute > 1200 ||
		closingMinute < 1320 ||
		1200%slotInterval != 0 ||
		1260%slotInterval != 0 {
		t.Fatal("la politica no admite el horario del fixture")
	}

	var allowedDuration int
	if err := database.DB.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM reservation_policy_durations
        WHERE policy_id = $1 AND duration_minutes = 60
    `, policyID).Scan(&allowedDuration); err != nil {
		t.Fatal(err)
	}
	if allowedDuration != 1 {
		t.Fatal("la politica no permite reservas de 60 minutos")
	}

	if err := database.DB.QueryRowContext(ctx, `
        SELECT id FROM activities
        WHERE name = 'Fútbol' AND is_active = true
    `).Scan(&activityID); err != nil {
		t.Fatalf("leer actividad: %v", err)
	}

	stamp := time.Now().UnixNano()
	baseRUT := int(stamp%7000000) + 20000000

	userIDs := make([]int, 2)
	reservationIDs := make([]int, 0, 2)

	// Cleanup estrictamente limitado a datos de esta prueba.
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(), 15*time.Second,
		)
		defer cleanupCancel()

		for i := len(reservationIDs) - 1; i >= 0; i-- {
			id := reservationIDs[i]

			for _, query := range []string{
				`DELETE FROM reservation_participant_audit
                 WHERE reservation_id = $1`,
				`DELETE FROM notifications
                 WHERE reservation_id = $1`,
				`DELETE FROM participants
                 WHERE reservation_id = $1`,
				`DELETE FROM reservations WHERE id = $1`,
			} {
				if _, err := database.DB.ExecContext(
					cleanupCtx, query, id,
				); err != nil {
					t.Errorf("limpieza reserva %d: %v", id, err)
				}
			}
		}

		for _, id := range userIDs {
			if id == 0 {
				continue
			}

			if _, err := database.DB.ExecContext(
				cleanupCtx,
				`DELETE FROM users WHERE id = $1`,
				id,
			); err != nil {
				t.Errorf("limpieza usuario %d: %v", id, err)
			}
		}
	}()

	for i := range userIDs {
		email := fmt.Sprintf(
			"res008.release.%d.%d@test.local", stamp, i,
		)
		rut := fmt.Sprintf(
			"%08d-%d", baseRUT+i, i%10,
		)

		err := database.DB.QueryRowContext(ctx, `
            INSERT INTO users (
                email, full_name, rut, is_admin, is_blocked
            )
            VALUES ($1, $2, $3, false, false)
            RETURNING id
        `,
			email,
			fmt.Sprintf("RES008 Release User %d", i),
			rut,
		).Scan(&userIDs[i])

		if err != nil {
			t.Fatalf("crear usuario %d: %v", i, err)
		}
	}

	now := businessclock.Now()
	startTime := time.Date(
		now.Year(), now.Month(), now.Day(),
		20, 0, 0, 0, businessclock.Location(),
	).AddDate(0, 0, 1)

	newReservation := func(userID int, start time.Time) (
		models.Reservation, error,
	) {
		request := models.Reservation{
			UserID:          userID,
			ResourceID:      resourceID,
			ActivityID:      &activityID,
			StartTime:       start,
			DurationMinutes: 60,
			Status:          models.ReservationStatusConfirmed,
		}

		return AddReservationWithPolicy(
			request,
			func(policy models.ReservationPolicy) error {
				if err := reservationrules.ValidateScheduleWithPolicy(
					request.StartTime,
					request.DurationMinutes,
					policy.OpeningMinute,
					policy.ClosingMinute,
					policy.SlotIntervalMinutes,
					policy.AllowedDurations,
				); err != nil {
					return err
				}

				return reservationrules.ValidateReservableWindow(
					businessclock.Now(),
					request.StartTime,
					policy.ReservableWindowDays,
				)
			},
		)
	}

	ownerID := userIDs[0]
	otherID := userIDs[1]

	// 1. Creacion real de la reserva grupal.
	first, err := newReservation(ownerID, startTime)
	if err != nil {
		t.Fatalf("crear primera reserva: %v", err)
	}
	reservationIDs = append(reservationIDs, first.ID)

	if first.ID == 0 ||
		first.Status != models.ReservationStatusPending ||
		first.ParticipantCount != 1 ||
		!first.IsGroupReservation {
		t.Fatalf(
			"reserva inicial incorrecta: id=%d status=%s participantes=%d",
			first.ID, first.Status, first.ParticipantCount,
		)
	}

	// 2. El sistema de disponibilidad debe mostrarla activa.
	availabilityContains := func(id int) bool {
		t.Helper()

		active, err := GetActiveReservationsForAvailability(
			startTime,
			startTime.Add(time.Hour),
			otherID,
			false,
		)
		if err != nil {
			t.Fatalf("consultar disponibilidad: %v", err)
		}

		for _, reservation := range active {
			if reservation.ID == id {
				return true
			}
		}
		return false
	}

	if !availabilityContains(first.ID) {
		t.Fatal("la reserva PENDING no ocupa disponibilidad")
	}

	// 3. Otro usuario no puede reservar la misma cancha y hora.
	_, err = newReservation(otherID, startTime)

	var postgresError interface {
		SQLState() string
	}

	if !errors.As(err, &postgresError) ||
		postgresError.SQLState() != "23P01" {
		t.Fatalf(
			"se esperaba rechazo de solapamiento 23P01; recibido: %v",
			err,
		)
	}

	t.Log(
		"RES008-13-PASS: PENDING ocupa horario y " +
			"rechaza reserva incompatible",
	)

	// 4. El owner tampoco puede gastar de nuevo su cupo semanal.
	consumedAt, frequencyDays, err :=
		GetLatestConsumingReservation(ownerID)

	if err != nil || consumedAt.IsZero() || frequencyDays <= 0 {
		t.Fatalf(
			"reserva PENDING no consume frecuencia: fecha=%v dias=%d err=%v",
			consumedAt, frequencyDays, err,
		)
	}

	_, err = newReservation(
		ownerID,
		startTime.Add(time.Hour),
	)

	var frequencyError RequestFrequencyError
	if !errors.As(err, &frequencyError) {
		t.Fatalf(
			"se esperaba RequestFrequencyError; recibido: %v",
			err,
		)
	}

	// 5. Vencimiento exacto: sigue PENDING.
	deadline := first.StartTime.Add(
		-time.Duration(deadlineMinutes) * time.Minute,
	)

	if !deadline.After(businessclock.Now()) {
		t.Fatal("el deadline debe estar en el futuro")
	}

	affected, err := ExpirePendingGroupReservations(deadline)
	if err != nil {
		t.Fatalf("vencimiento exacto: %v", err)
	}
	if affected != 0 {
		t.Fatalf(
			"no debe cancelar exactamente en el deadline: %d",
			affected,
		)
	}

	// Simula únicamente el instante suministrado al proceso
	// de vencimiento; no modifica el reloj del servidor.
	affected, err = ExpirePendingGroupReservations(
		deadline.Add(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("expirar reserva PENDING: %v", err)
	}
	if affected != 1 {
		t.Fatalf("reservas expiradas: esperado 1, obtenido %d", affected)
	}

	var status, cancellationReason string
	if err := database.DB.QueryRowContext(ctx, `
        SELECT status, COALESCE(cancellation_reason, '')
        FROM reservations
        WHERE id = $1
    `, first.ID).Scan(&status, &cancellationReason); err != nil {
		t.Fatalf("leer reserva cancelada: %v", err)
	}

	if status != models.ReservationStatusCancelled ||
		cancellationReason != models.CancellationReasonMinimumNotMet {
		t.Fatalf(
			"cancelacion incorrecta: status=%s motivo=%s",
			status, cancellationReason,
		)
	}

	// 6. La reserva cancelada deja de ocupar el horario.
	if availabilityContains(first.ID) {
		t.Fatal("reserva CANCELLED sigue ocupando horario")
	}

	// 7. La reserva cancelada deja de consumir frecuencia.
	_, _, err = GetLatestConsumingReservation(ownerID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf(
			"la reserva CANCELLED sigue consumiendo frecuencia: %v",
			err,
		)
	}

	// 8. El vencimiento repetido no altera la reserva ya cancelada.
	affected, err = ExpirePendingGroupReservations(
		deadline.Add(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("vencimiento repetido: %v", err)
	}
	if affected != 0 {
		t.Fatalf(
			"vencimiento repetido modifico reservas: %d",
			affected,
		)
	}

	// 9. El mismo owner vuelve a reservar el MISMO horario.
	// Esto prueba simultaneamente la liberacion del recurso
	// y la oportunidad semanal mediante la creacion real.
	second, err := newReservation(ownerID, startTime)
	if err != nil {
		t.Fatalf(
			"no se pudo reutilizar horario y frecuencia: %v",
			err,
		)
	}
	reservationIDs = append(reservationIDs, second.ID)

	if second.ID == 0 ||
		second.ID == first.ID ||
		second.Status != models.ReservationStatusPending ||
		second.ParticipantCount != 1 ||
		!availabilityContains(second.ID) {
		t.Fatalf(
			"segunda reserva incorrecta: id=%d status=%s count=%d",
			second.ID, second.Status, second.ParticipantCount,
		)
	}

	t.Log(
		"RES008-15-PASS: CANCELLED libera horario y " +
			"frecuencia; nueva reserva PENDING creada",
	)
}

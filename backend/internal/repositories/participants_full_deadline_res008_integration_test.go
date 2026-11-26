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

	"poli-redi-api/internal/database"
)

// Ejercita ChangeParticipation completo: una solicitud empieza antes
// del plazo, espera el advisory lock y continúa después del límite.
// Ninguna modificación de participantes, reserva o auditoría debe persistir.
func TestRES008ChangeParticipationDeadlineLockIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efímero RES-008")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Path != "/poliredi_res008_ephemeral" {
		t.Fatal("se exige base PostgreSQL efímera exclusiva")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conectar PG16: %v", err)
	}
	defer database.Close()

	db := database.DB
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)
	defer cancel()

	// Política y recurso reales de los fixtures MVP2.
	var policyID, resourceID, activityID int
	var capacity, minimum, deadlineMinutes int
	var reservableWindowDays, openingMinute int
	var closingMinute, slotIntervalMinutes int

	err = db.QueryRowContext(ctx, `
		SELECT p.id, r.id, r.capacity,
		       gr.minimum_participants,
		       p.confirmation_deadline_minutes,
		       p.reservable_window_days,
		       p.opening_minute,
		       p.closing_minute,
		       p.slot_interval_minutes
		FROM reservation_policies p
		JOIN reservation_policy_group_resources gr
		  ON gr.policy_id = p.id
		JOIN resources r ON r.id = gr.resource_id
		WHERE p.idempotency_key = 'mvp2-group-resource-rules-v1'
		  AND r.name = 'Cancha 1, Centro Deportivo'
		  AND r.reservation_mode = 'RESERVABLE'
	`).Scan(
		&policyID, &resourceID, &capacity,
		&minimum, &deadlineMinutes,
		&reservableWindowDays, &openingMinute,
		&closingMinute, &slotIntervalMinutes,
	)
	if err != nil {
		t.Fatalf("cargar política grupal: %v", err)
	}

	if minimum != 10 || capacity < minimum ||
		deadlineMinutes != 60 {
		t.Fatalf(
			"fixture incompatible: mínimo=%d capacidad=%d plazo=%d",
			minimum, capacity, deadlineMinutes,
		)
	}

	if err := db.QueryRowContext(
		ctx,
		`SELECT id FROM activities WHERE name = 'Fútbol'`,
	).Scan(&activityID); err != nil {
		t.Fatalf("cargar actividad: %v", err)
	}

	stamp := time.Now().UnixNano()
	baseRUT := int(stamp%7000000) + 20000000
	var users [3]int

	for i := range users {
		email := fmt.Sprintf(
			"res008.deadline.%d.%d@test.local", stamp, i,
		)
		rut := fmt.Sprintf("%08d-%d", baseRUT+i, i%10)

		err := db.QueryRowContext(ctx, `
			INSERT INTO users
			  (email, full_name, rut, is_admin, is_blocked)
			VALUES ($1, $2, $3, false, false)
			RETURNING id
		`, email, fmt.Sprintf("RES008 User %d", i), rut).
			Scan(&users[i])
		if err != nil {
			t.Fatalf("crear usuario %d: %v", i, err)
		}
	}

	code := fmt.Sprintf("TEST-%d", stamp)

	// Reserva con horario institucional válido y deadline futuro.
	// El reloj utilizado es el del servidor PostgreSQL.
	var serverNow time.Time
	if err := db.QueryRowContext(
		ctx, `SELECT clock_timestamp()`,
	).Scan(&serverNow); err != nil {
		t.Fatalf("leer hora del servidor: %v", err)
	}

	// El comienzo de la reserva debe coincidir con un
	// horario permitido por la politica real del MVP2.
	// Buscamos un slot posterior al margen de confirmacion.
	targetStart := serverNow.Add(
		time.Duration(deadlineMinutes)*time.Minute +
			15*time.Second,
	)

	startTime := firstFuturePolicySlot(
		targetStart,
		reservableWindowDays,
		openingMinute,
		closingMinute,
		slotIntervalMinutes,
		60,
	)

	if startTime.IsZero() {
		t.Fatal("no existe slot futuro permitido por la politica")
	}

	// La política temporal vence en el próximo minuto permitido.
	// Se conserva el slot institucional válido.
	difference := startTime.Sub(serverNow)
	shortDeadlineMinutes := int(difference / time.Minute)

	if difference-time.Duration(shortDeadlineMinutes)*time.Minute <
		20*time.Second {
		shortDeadlineMinutes--
	}

	if shortDeadlineMinutes < 1 {
		t.Fatal("plazo de prueba inválido")
	}

	deadlineAt := startTime.Add(
		-time.Duration(shortDeadlineMinutes) * time.Minute,
	)

	if !deadlineAt.After(serverNow) {
		t.Fatalf(
			"fixture sin plazo futuro: now=%v deadline=%v",
			serverNow, deadlineAt,
		)
	}

	// No mantener una prueba activa durante la noche o
	// hasta un siguiente periodo institucional lejano.
	if until := deadlineAt.Sub(serverNow); until > 90*time.Second {
		t.Skipf(
			"proximo slot legal distante: start=%v deadline=%v",
			startTime, deadlineAt,
		)
	}

	t.Logf(
		"slot legal=%v; deadline=%v; espera=%v",
		startTime,
		deadlineAt,
		deadlineAt.Sub(serverNow).Round(time.Second),
	)

	// RES008_EPHEMERAL_POLICY_V1:
	// Copia aislada, sin alterar una política publicada existente.
	originalPolicyID := policyID
	var temporaryPolicyID int

	err = db.QueryRowContext(ctx, `
        INSERT INTO reservation_policies (
            reservable_window_days,
            request_frequency_days,
            confirmation_deadline_minutes,
            minimum_participants,
            opening_minute,
            closing_minute,
            slot_interval_minutes,
            effective_from,
            effective_to,
            created_by_user_id,
            is_published,
            late_withdrawal_minutes,
            group_recovery_deadline_minutes
        )
        SELECT
            reservable_window_days,
            request_frequency_days,
            $2,
            minimum_participants,
            opening_minute,
            closing_minute,
            slot_interval_minutes,
            effective_from,
            effective_to,
            created_by_user_id,
            false,
            late_withdrawal_minutes,
            group_recovery_deadline_minutes
        FROM reservation_policies
        WHERE id = $1
        RETURNING id
    `, originalPolicyID, shortDeadlineMinutes).Scan(
		&temporaryPolicyID,
	)
	if err != nil {
		t.Fatalf("crear política temporal: %v", err)
	}

	// Se ejecuta después de limpiar la reserva, por orden LIFO.
	defer func() {
		cleanupCtx := context.Background()
		for _, query := range []string{
			"DELETE FROM reservation_policy_group_resources WHERE policy_id = $1",
			"DELETE FROM reservation_policy_durations WHERE policy_id = $1",
			"DELETE FROM reservation_policy_resources WHERE policy_id = $1",
			"DELETE FROM reservation_policies WHERE id = $1",
		} {
			_, _ = db.ExecContext(
				cleanupCtx, query, temporaryPolicyID,
			)
		}
	}()

	for _, query := range []string{
		`INSERT INTO reservation_policy_resources
            (policy_id, resource_id)
         SELECT $1, resource_id
         FROM reservation_policy_resources
         WHERE policy_id = $2`,

		`INSERT INTO reservation_policy_durations
            (policy_id, duration_minutes)
         SELECT $1, duration_minutes
         FROM reservation_policy_durations
         WHERE policy_id = $2`,

		`INSERT INTO reservation_policy_group_resources
            (policy_id, resource_id, minimum_participants)
         SELECT $1, resource_id, minimum_participants
         FROM reservation_policy_group_resources
         WHERE policy_id = $2`,
	} {
		if _, err := db.ExecContext(
			ctx, query, temporaryPolicyID, originalPolicyID,
		); err != nil {
			t.Fatalf("copiar alcance de política temporal: %v", err)
		}
	}

	// RES008_TEST_POLICY_SWAP:
	// Solo se permite en la base desechable validada al
	// comienzo de esta prueba. La restriccion de una unica
	// politica publicada permanece activa.
	swapPublished := func(
		operationCtx context.Context,
		fromID, toID int,
	) error {
		tx, err := db.BeginTx(operationCtx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		result, err := tx.ExecContext(
			operationCtx,
			`UPDATE reservation_policies
             SET is_published = false
             WHERE id = $1 AND is_published = true`,
			fromID,
		)
		if err != nil {
			return err
		}

		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf(
				"politica origen %d no publicada", fromID,
			)
		}

		result, err = tx.ExecContext(
			operationCtx,
			`UPDATE reservation_policies
             SET is_published = true
             WHERE id = $1 AND is_published = false`,
			toID,
		)
		if err != nil {
			return err
		}

		count, err = result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf(
				"politica destino %d no disponible", toID,
			)
		}

		return tx.Commit()
	}

	if err := swapPublished(
		ctx, originalPolicyID, temporaryPolicyID,
	); err != nil {
		t.Fatalf(
			"activar politica efimera: %v", err,
		)
	}

	// El defer de limpieza de reserva se registra mas
	// adelante. Por orden LIFO, se elimina primero la
	// reserva, luego se restaura la politica original
	// y finalmente se elimina la copia de prueba.
	defer func() {
		restoreCtx, cancelRestore := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancelRestore()

		if err := swapPublished(
			restoreCtx,
			temporaryPolicyID,
			originalPolicyID,
		); err != nil {
			t.Errorf(
				"restaurar politica publicada: %v", err,
			)
		}
	}()

	policyID = temporaryPolicyID
	deadlineMinutes = shortDeadlineMinutes

	t.Logf(
		"política efímera=%d; plazo=%d minutos; deadline=%v",
		policyID, deadlineMinutes, deadlineAt,
	)

	var reservationID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO reservations (
			policy_id, user_id, resource_id, activity_id,
			start_time, duration_minutes, status,
			join_code_hash, group_capacity_snapshot,
			group_minimum_participants_snapshot
		)
		VALUES (
			$1, $2, $3, $4, $5, 60, 'PENDING',
			$6, $7, $8
		)
		RETURNING id
	`,
		policyID, users[0], resourceID, activityID,
		startTime, codeHash(code), capacity, minimum,
	).Scan(&reservationID)
	if err != nil {
		t.Fatalf("crear reserva PENDING: %v", err)
	}

	defer func() {
		cleanupCtx := context.Background()

		for _, query := range []string{
			"DELETE FROM reservation_participant_audit WHERE reservation_id = $1",
			"DELETE FROM notifications WHERE reservation_id = $1",
			"DELETE FROM participants WHERE reservation_id = $1",
			"DELETE FROM reservations WHERE id = $1",
		} {
			_, _ = db.ExecContext(
				cleanupCtx, query, reservationID,
			)
		}

		for _, id := range users {
			_, _ = db.ExecContext(
				cleanupCtx,
				"DELETE FROM users WHERE id = $1",
				id,
			)
		}
	}()

	// Solicitante: único participante inicial.
	_, err = db.ExecContext(ctx, `
		INSERT INTO participants (
			reservation_id, user_id, status,
			is_owner, confirmed_at
		)
		VALUES ($1, $2, 'CONFIRMED', true, clock_timestamp())
	`, reservationID, users[0])
	if err != nil {
		t.Fatalf("insertar solicitante: %v", err)
	}

	// Un participante no propietario ya está confirmado.
	// El intento tardío de retirada debe conservarlo.
	_, err = db.ExecContext(ctx, `
        INSERT INTO participants (
            reservation_id, user_id, status,
            is_owner, confirmed_at
        )
        VALUES ($1, $2, 'CONFIRMED', false, clock_timestamp())
    `, reservationID, users[2])
	if err != nil {
		t.Fatalf("preparar participante para retirada: %v", err)
	}

	// Primera transacción: retiene el mismo advisory lock
	// que solicita ChangeParticipation.
	holder, err := db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		t.Fatalf("abrir transacción bloqueadora: %v", err)
	}
	defer holder.Rollback()

	_, err = holder.ExecContext(
		ctx,
		`SELECT pg_advisory_xact_lock(73002, $1)`,
		users[1],
	)
	if err != nil {
		t.Fatalf("adquirir bloqueo: %v", err)
	}

	outcome := make(chan error, 1)

	// Segunda transacción: función real de producción.
	go func() {
		_, joinErr := ChangeParticipation(
			code, users[1], true,
		)
		outcome <- joinErr
	}()

	// Observar en PostgreSQL una espera de bloqueo real.
	observed := false
	for i := 0; i < 200; i++ {
		var blocked bool

		err = db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_stat_activity a
				WHERE a.datname = current_database()
				  AND a.usename = current_user
				  AND a.pid <> pg_backend_pid()
				  AND a.wait_event_type = 'Lock'
				  AND a.wait_event = 'advisory'
			)
		`).Scan(&blocked)
		if err != nil {
			t.Fatalf("consultar espera: %v", err)
		}

		if blocked {
			var observedAt time.Time
			err = db.QueryRowContext(
				ctx, `SELECT clock_timestamp()`,
			).Scan(&observedAt)
			if err != nil {
				t.Fatal(err)
			}

			if !observedAt.Before(deadlineAt) {
				t.Fatal("espera detectada demasiado tarde")
			}

			observed = true
			break
		}

		select {
		case early := <-outcome:
			t.Fatalf(
				"incorporación terminó antes de liberar bloqueo: %v",
				early,
			)
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	if !observed {
		t.Fatal("no se observó bloqueo real en PostgreSQL")
	}

	// Mantener el bloqueo hasta sobrepasar el deadline.
	for {
		var current time.Time

		if err := db.QueryRowContext(
			ctx, `SELECT clock_timestamp()`,
		).Scan(&current); err != nil {
			t.Fatalf("consultar hora PG16: %v", err)
		}

		if current.After(deadlineAt.Add(30 * time.Millisecond)) {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("timeout cruzando deadline: %v", ctx.Err())
		}
		if remaining := deadlineAt.Sub(current); remaining > 2*time.Second {
			time.Sleep(remaining - time.Second)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}

	if err := holder.Rollback(); err != nil {
		t.Fatalf("liberar bloqueo: %v", err)
	}

	var participationErr error

	select {
	case participationErr = <-outcome:
	case <-ctx.Done():
		t.Fatalf("timeout esperando incorporación: %v", ctx.Err())
	}

	if !errors.Is(
		participationErr,
		ErrParticipationWindowClosed,
	) {
		t.Fatalf(
			"se esperaba ErrParticipationWindowClosed; obtenido: %v",
			participationErr,
		)
	}

	// Segunda operación real: retirada de un participante
	// confirmado, después del mismo deadline.
	_, withdrawalErr := ChangeParticipation(
		code, users[2], false,
	)
	if !errors.Is(withdrawalErr, ErrParticipationWindowClosed) {
		t.Fatalf(
			"retirada tardía: esperado ErrParticipationWindowClosed; obtenido: %v",
			withdrawalErr,
		)
	}

	// Verificar ausencia de efectos persistidos.
	var confirmedCount, joiningRows, auditRows int
	var reservationStatus string

	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM participants
		WHERE reservation_id = $1
		  AND status = 'CONFIRMED'
	`, reservationID).Scan(&confirmedCount)
	if err != nil {
		t.Fatal(err)
	}

	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM participants
		WHERE reservation_id = $1
		  AND user_id = $2
	`, reservationID, users[1]).Scan(&joiningRows)
	if err != nil {
		t.Fatal(err)
	}

	err = db.QueryRowContext(ctx, `
		SELECT status FROM reservations WHERE id = $1
	`, reservationID).Scan(&reservationStatus)
	if err != nil {
		t.Fatal(err)
	}

	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM reservation_participant_audit
		WHERE reservation_id = $1
	`, reservationID).Scan(&auditRows)
	if err != nil {
		t.Fatal(err)
	}

	if confirmedCount != 2 ||
		joiningRows != 0 ||
		reservationStatus != "PENDING" ||
		auditRows != 0 {
		t.Fatalf(
			"efectos inesperados: count=%d joiner=%d status=%s audit=%d",
			confirmedCount, joiningRows,
			reservationStatus, auditRows,
		)
	}

	t.Log(
		"RES008-10-PASS: incorporación y retirada tardías " +
			"rechazadas; conteo=2, estado=PENDING, " +
			"sin cambios de participantes ni auditoría",
	)

	t.Log(
		"PASS: ChangeParticipation rechazó incorporación tardía " +
			"después de un bloqueo real; conteo=2, " +
			"reserva=PENDING, sin participante ni auditoría",
	)
}

package repositories

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
)

func TestRES008IdempotencyAndCapacityIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL RES-008 efimero aislado")
	}

	databaseURL, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}

	if databaseURL.Hostname() != "127.0.0.1" &&
		databaseURL.Hostname() != "localhost" {
		t.Fatal("prohibido utilizar PostgreSQL remoto")
	}

	if databaseURL.Path != "/poliredi_res008_ephemeral" {
		t.Fatal("prohibido utilizar una base no efimera")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conectar PostgreSQL: %v", err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 90*time.Second,
	)
	defer cancel()

	var policyID, resourceID, capacity, minimum int
	var activityID int

	err = database.DB.QueryRowContext(ctx, `
        SELECT
            p.id,
            r.id,
            r.capacity,
            gr.minimum_participants
        FROM reservation_policies p
        JOIN reservation_policy_group_resources gr
            ON gr.policy_id = p.id
        JOIN resources r
            ON r.id = gr.resource_id
        WHERE p.idempotency_key = 'mvp2-group-resource-rules-v1'
          AND p.is_published = true
          AND r.name = 'Cancha 1, Centro Deportivo'
          AND r.reservation_mode = 'RESERVABLE'
    `).Scan(&policyID, &resourceID, &capacity, &minimum)
	if err != nil {
		t.Fatalf("leer política y recurso: %v", err)
	}

	if capacity != 22 || minimum != 10 {
		t.Fatalf(
			"fixture inesperado: capacidad=%d minimo=%d",
			capacity, minimum,
		)
	}

	if err := database.DB.QueryRowContext(
		ctx,
		`SELECT id FROM activities WHERE name = 'Fútbol'`,
	).Scan(&activityID); err != nil {
		t.Fatalf("leer actividad: %v", err)
	}

	stamp := time.Now().UnixNano()
	baseRUT := int(stamp%7000000) + 20000000

	// Capacidad + dos solicitantes extra para comprobar concurrencia.
	userIDs := make([]int, capacity+2)
	var reservationID int

	defer func() {
		cleanupCtx, cancelCleanup := context.WithTimeout(
			context.Background(), 15*time.Second,
		)
		defer cancelCleanup()

		if reservationID != 0 {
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
					cleanupCtx, query, reservationID,
				); err != nil {
					t.Errorf("limpieza reserva: %v", err)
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
			"res008.capacity.%d.%d@test.local", stamp, i,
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
        `, email, fmt.Sprintf("RES008 User %d", i), rut).
			Scan(&userIDs[i])

		if err != nil {
			t.Fatalf("crear usuario %d: %v", i, err)
		}
	}

	now := businessclock.Now()
	startTime := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		20, 0, 0, 0,
		businessclock.Location(),
	).AddDate(0, 0, 1)

	joinCode := fmt.Sprintf("TEST-%d", stamp)

	err = database.DB.QueryRowContext(ctx, `
        INSERT INTO reservations (
            policy_id,
            user_id,
            resource_id,
            activity_id,
            start_time,
            duration_minutes,
            status,
            join_code_hash,
            group_capacity_snapshot,
            group_minimum_participants_snapshot
        )
        VALUES (
            $1, $2, $3, $4, $5, 60, 'PENDING',
            $6, $7, $8
        )
        RETURNING id
    `,
		policyID,
		userIDs[0],
		resourceID,
		activityID,
		startTime,
		codeHash(joinCode),
		capacity,
		minimum,
	).Scan(&reservationID)

	if err != nil {
		t.Fatalf("crear reserva grupal: %v", err)
	}

	_, err = database.DB.ExecContext(ctx, `
        INSERT INTO participants (
            reservation_id,
            user_id,
            status,
            is_owner,
            confirmed_at
        )
        VALUES ($1, $2, 'CONFIRMED', true, CURRENT_TIMESTAMP)
    `, reservationID, userIDs[0])
	if err != nil {
		t.Fatalf("registrar owner: %v", err)
	}

	snapshot := func() (string, int, int) {
		t.Helper()

		var status string
		var confirmedCount, auditCount int

		if err := database.DB.QueryRowContext(ctx, `
            SELECT status FROM reservations WHERE id = $1
        `, reservationID).Scan(&status); err != nil {
			t.Fatalf("leer estado: %v", err)
		}

		if err := database.DB.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM participants
            WHERE reservation_id = $1
              AND status = 'CONFIRMED'
        `, reservationID).Scan(&confirmedCount); err != nil {
			t.Fatalf("contar participantes: %v", err)
		}

		if err := database.DB.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM reservation_participant_audit
            WHERE reservation_id = $1
        `, reservationID).Scan(&auditCount); err != nil {
			t.Fatalf("contar auditoría: %v", err)
		}

		return status, confirmedCount, auditCount
	}

	countRows := func(userID int) int {
		t.Helper()

		var count int
		if err := database.DB.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM participants
            WHERE reservation_id = $1 AND user_id = $2
        `, reservationID, userID).Scan(&count); err != nil {
			t.Fatalf("contar filas de usuario: %v", err)
		}
		return count
	}

	// Llegar a 21/22 mediante la operación real.
	for i := 1; i <= capacity-2; i++ {
		progress, err := ChangeParticipation(
			joinCode, userIDs[i], true,
		)
		if err != nil {
			t.Fatalf("confirmación %d: %v", i, err)
		}

		if progress.ParticipantCount != i+1 {
			t.Fatalf(
				"conteo %d: esperado %d, recibido %d",
				i, i+1, progress.ParticipantCount,
			)
		}
	}

	status, count, auditBefore := snapshot()
	if status != "CONFIRMED" || count != capacity-1 {
		t.Fatalf(
			"antes del último cupo: %s %d/%d",
			status, count, capacity,
		)
	}

	// Criterio 02: incorporar el participante 22 y repetir.
	lastUser := userIDs[capacity-1]

	progress, err := ChangeParticipation(
		joinCode, lastUser, true,
	)
	if err != nil {
		t.Fatalf("llenar último cupo: %v", err)
	}
	if progress.ParticipantCount != capacity {
		t.Fatalf("último cupo: %d", progress.ParticipantCount)
	}

	status, count, auditAfterJoin := snapshot()
	if status != "CONFIRMED" ||
		count != capacity ||
		countRows(lastUser) != 1 ||
		auditAfterJoin <= auditBefore {
		t.Fatalf(
			"primera incorporación inválida: status=%s count=%d audit=%d",
			status, count, auditAfterJoin,
		)
	}

	repeated, err := ChangeParticipation(
		joinCode, lastUser, true,
	)
	if err != nil {
		t.Fatalf("confirmación repetida: %v", err)
	}

	status, count, auditAfterRepeat := snapshot()
	if repeated.ParticipantCount != capacity ||
		status != "CONFIRMED" ||
		count != capacity ||
		countRows(lastUser) != 1 ||
		auditAfterRepeat != auditAfterJoin {
		t.Fatal("confirmación repetida modificó datos")
	}

	t.Log(
		"RES008-02-PASS: una fila, conteo constante, " +
			"auditoría sin duplicados",
	)

	// Criterio 07: intentar agregar un participante 23.
	overflowUser := userIDs[capacity]

	_, err = ChangeParticipation(
		joinCode, overflowUser, true,
	)
	if !errors.Is(err, ErrGroupCapacity) {
		t.Fatalf(
			"se esperaba ErrGroupCapacity; recibido: %v", err,
		)
	}

	status, count, auditAfterReject := snapshot()
	if status != "CONFIRMED" ||
		count != capacity ||
		countRows(overflowUser) != 0 ||
		auditAfterReject != auditAfterRepeat {
		t.Fatal("rechazo por capacidad modificó datos")
	}

	t.Log(
		"RES008-07-PASS: cupo 23 rechazado sin " +
			"participación ni auditoría",
	)

	// Concurrencia: liberar un cupo y disputar el último.
	_, err = ChangeParticipation(
		joinCode, lastUser, false,
	)
	if err != nil {
		t.Fatalf("liberar cupo: %v", err)
	}

	_, count, auditBeforeRace := snapshot()
	if count != capacity-1 {
		t.Fatalf("cupo no liberado: %d", count)
	}

	raceUsers := []int{
		userIDs[capacity],
		userIDs[capacity+1],
	}

	type result struct {
		userID int
		err    error
	}

	start := make(chan struct{})
	results := make(chan result, len(raceUsers))

	for _, candidate := range raceUsers {
		go func(userID int) {
			<-start
			_, err := ChangeParticipation(
				joinCode, userID, true,
			)
			results <- result{
				userID: userID,
				err:    err,
			}
		}(candidate)
	}

	close(start)

	successCount := 0

	for range raceUsers {
		outcome := <-results

		if outcome.err == nil {
			successCount++
			continue
		}

		if errors.Is(outcome.err, ErrGroupCapacity) {
			continue
		}

		// SERIALIZABLE puede abortar una transacción
		// concurrente con SQLSTATE 40001. Es un rechazo
		// válido, pero no debe haber escritura parcial.
		if strings.Contains(
			outcome.err.Error(), "SQLSTATE 40001",
		) {
			continue
		}

		t.Fatalf(
			"error concurrente inesperado para %d: %v",
			outcome.userID, outcome.err,
		)
	}

	status, count, auditAfterRace := snapshot()

	joinedRaceUsers := countRows(raceUsers[0]) +
		countRows(raceUsers[1])

	if successCount != 1 ||
		joinedRaceUsers != 1 ||
		count != capacity ||
		status != "CONFIRMED" ||
		auditAfterRace != auditBeforeRace+1 {
		t.Fatalf(
			"concurrencia inválida: success=%d rows=%d "+
				"count=%d status=%s auditDelta=%d",
			successCount,
			joinedRaceUsers,
			count,
			status,
			auditAfterRace-auditBeforeRace,
		)
	}

	t.Log(
		"RES008-CONCURRENCY-PASS: dos aspirantes, " +
			"un único cupo, sin sobrecapacidad",
	)
}

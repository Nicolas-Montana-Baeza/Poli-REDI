package repositories

import (
	"context"
	"database/sql"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/database"
)

func TestRES008ParticipationDecisionClockIntegration(
	t *testing.T,
) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero RES-008")
	}

	rawURL := os.Getenv("DATABASE_URL")
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("DATABASE_URL invalida: %v", err)
	}

	hostname := parsed.Hostname()
	if hostname != "localhost" &&
		hostname != "127.0.0.1" &&
		hostname != "::1" {
		t.Fatal("se exige PostgreSQL local efimero")
	}

	if parsed.Scheme != "postgres" &&
		parsed.Scheme != "postgresql" {
		t.Fatal("se exige URL PostgreSQL")
	}

	if net.ParseIP(hostname) == nil && hostname != "localhost" {
		t.Fatal("host no permitido")
	}

	dbName := strings.TrimPrefix(parsed.Path, "/")
	if !strings.HasPrefix(
		dbName,
		"poliredi_res008_ephemeral",
	) {
		t.Fatal("nombre de BD efimera RES-008 obligatorio")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conexion PG16: %v", err)
	}
	defer database.Close()

	ctx := context.Background()
	tx, err := database.DB.BeginTx(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		t.Fatalf("iniciar transaccion: %v", err)
	}
	defer tx.Rollback()

	var startedAt time.Time
	if err := tx.QueryRowContext(
		ctx,
		`SELECT CURRENT_TIMESTAMP`,
	).Scan(&startedAt); err != nil {
		t.Fatalf("leer inicio transaccional: %v", err)
	}

	// Simula una espera dentro de la transaccion.
	// El reloj de decisión debe reflejar el tiempo
	// posterior, no su instante de inicio.
	if _, err := tx.ExecContext(
		ctx,
		`SELECT pg_sleep(0.05)`,
	); err != nil {
		t.Fatalf("simular espera: %v", err)
	}

	decisionAt, err := participantDecisionNow(ctx, tx)
	if err != nil {
		t.Fatalf("leer reloj de decision: %v", err)
	}

	if !decisionAt.After(startedAt) {
		t.Fatalf(
			"reloj obsoleto: inicio=%v decision=%v",
			startedAt,
			decisionAt,
		)
	}

	// Fijamos el deadline entre el comienzo de
	// transacción y la decisión efectiva.
	deadline := startedAt.Add(10 * time.Millisecond)
	reservationStart := deadline.Add(time.Hour)

	if !participantConfirmationWindowOpen(
		startedAt,
		reservationStart,
		60,
	) {
		t.Fatal("el instante inicial debía estar permitido")
	}

	if participantConfirmationWindowOpen(
		decisionAt,
		reservationStart,
		60,
	) {
		t.Fatal("se aceptó una decisión posterior al deadline")
	}

	if !participantConfirmationWindowOpen(
		deadline,
		reservationStart,
		60,
	) {
		t.Fatal("el instante exacto debía estar permitido")
	}
}

// TestRES008AdvisoryLockDeadlineIntegration verifica que una transaccion
// SERIALIZABLE que espera el advisory lock utilizado por ChangeParticipation
// evalua el limite con la hora posterior a la espera.
func TestRES008AdvisoryLockDeadlineIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_INTEGRATION") != "1" ||
		os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_RES008_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL 16 efimero RES-008")
	}

	parsed, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil ||
		parsed.Scheme != "postgres" ||
		parsed.Hostname() != "127.0.0.1" ||
		parsed.Path != "/poliredi_res008_ephemeral" {
		t.Fatal("se exige base RES-008 efimera en localhost")
	}

	database.Close()
	if err := database.Connect(); err != nil {
		t.Fatalf("conectar PostgreSQL: %v", err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	lockID := int(time.Now().UnixNano() % 1000000000)

	holder, err := database.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("crear transaccion bloqueadora: %v", err)
	}
	defer holder.Rollback()

	if _, err := holder.ExecContext(
		ctx,
		`SELECT pg_advisory_xact_lock(73002, $1)`,
		lockID,
	); err != nil {
		t.Fatalf("adquirir advisory lock: %v", err)
	}

	type readyInfo struct {
		started time.Time
		pid     int
	}

	type resultInfo struct {
		decision time.Time
		err      error
	}

	ready := make(chan readyInfo, 1)
	done := make(chan resultInfo, 1)

	go func() {
		tx, err := database.DB.BeginTx(
			ctx,
			&sql.TxOptions{
				Isolation: sql.LevelSerializable,
			},
		)
		if err != nil {
			done <- resultInfo{err: err}
			return
		}
		defer tx.Rollback()

		var started time.Time
		var pid int

		err = tx.QueryRowContext(
			ctx,
			`SELECT CURRENT_TIMESTAMP, pg_backend_pid()`,
		).Scan(&started, &pid)

		if err != nil {
			done <- resultInfo{err: err}
			return
		}

		ready <- readyInfo{
			started: started,
			pid:     pid,
		}

		// Bloqueo real: misma clave que ChangeParticipation.
		_, err = tx.ExecContext(
			ctx,
			`SELECT pg_advisory_xact_lock(73002, $1)`,
			lockID,
		)
		if err != nil {
			done <- resultInfo{err: err}
			return
		}

		decision, err := participantDecisionNow(ctx, tx)
		done <- resultInfo{
			decision: decision,
			err:      err,
		}
	}()

	var started readyInfo

	select {
	case started = <-ready:
	case result := <-done:
		t.Fatalf(
			"la transaccion termino antes del bloqueo: %v",
			result.err,
		)
	case <-ctx.Done():
		t.Fatalf("timeout preparando espera: %v", ctx.Err())
	}

	deadline := started.started.Add(40 * time.Millisecond)
	reservationStart := deadline.Add(time.Hour)

	if !participantConfirmationWindowOpen(
		started.started,
		reservationStart,
		60,
	) {
		t.Fatal("el inicio transaccional debia estar permitido")
	}

	// PostgreSQL debe confirmar que la segunda transaccion
	// efectivamente esta esperando un advisory lock.
	blocked := false

	for attempt := 0; attempt < 150; attempt++ {
		var eventType, event string

		err := database.DB.QueryRowContext(
			ctx,
			`SELECT
                COALESCE(wait_event_type, ''),
                COALESCE(wait_event, '')
             FROM pg_stat_activity
             WHERE pid = $1`,
			started.pid,
		).Scan(&eventType, &event)

		if err != nil {
			t.Fatalf("inspeccionar espera PostgreSQL: %v", err)
		}

		if eventType == "Lock" && event == "advisory" {
			blocked = true
			break
		}

		select {
		case result := <-done:
			t.Fatalf(
				"transaccion termino sin esperar bloqueo: %v",
				result.err,
			)
		default:
		}

		time.Sleep(10 * time.Millisecond)
	}

	if !blocked {
		t.Fatal("no se observo espera real de advisory lock")
	}

	// Mantener el bloqueo hasta cruzar el deadline.
	time.Sleep(120 * time.Millisecond)

	var beforeRelease time.Time
	err = database.DB.QueryRowContext(
		ctx,
		`SELECT clock_timestamp()`,
	).Scan(&beforeRelease)

	if err != nil {
		t.Fatalf("leer reloj antes de liberar: %v", err)
	}

	if !beforeRelease.After(deadline) {
		t.Fatal("el deadline no fue superado durante la espera")
	}

	if err := holder.Rollback(); err != nil {
		t.Fatalf("liberar advisory lock: %v", err)
	}

	var result resultInfo

	select {
	case result = <-done:
	case <-ctx.Done():
		t.Fatalf("timeout al liberar bloqueo: %v", ctx.Err())
	}

	if result.err != nil {
		t.Fatalf(
			"consultar reloj tras bloqueo: %v",
			result.err,
		)
	}

	if !result.decision.After(deadline) {
		t.Fatalf(
			"reloj obsoleto: deadline=%v decision=%v",
			deadline,
			result.decision,
		)
	}

	if participantConfirmationWindowOpen(
		result.decision,
		reservationStart,
		60,
	) {
		t.Fatal("se admitio una decision despues del deadline")
	}

	if !participantConfirmationWindowOpen(
		deadline,
		reservationStart,
		60,
	) {
		t.Fatal("se rechazo el instante inclusivo")
	}

	t.Log(
		"PASS: bloqueo real, deadline cruzado, " +
			"hora posterior y decision fuera de plazo rechazada",
	)
}

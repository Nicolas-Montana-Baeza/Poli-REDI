package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// Clave exclusiva de SEC-006 dentro de la base.
	sec006AdvisoryKey int64 = 60060025

	// Esta tabla NO se crea automaticamente.
	// Su inicializacion exigira una linea base aprobada.
	sec006HistoryTable = "public.sec006_schema_migrations"
)

var (
	errMigrationBusy = errors.New(
		"SEC006: otra migracion mantiene el bloqueo",
	)

	errHistoryNotReady = errors.New(
		"SEC006: historial inexistente o inaccesible",
	)
)

// migrationSession mantiene una unica conexion PostgreSQL.
// No utiliza un pool ni cambia de conexion entre migraciones.
type migrationSession struct {
	conn   *pgx.Conn
	locked bool
}

// withMigrationLock comprueba el usuario de sesion,
// adquiere un bloqueo consultivo y lo libera al terminar.
//
// El caller conserva la responsabilidad de cerrar conn.
func withMigrationLock(
	ctx context.Context,
	conn *pgx.Conn,
	work func(*migrationSession) error,
) (result error) {
	if ctx == nil || conn == nil || work == nil {
		return errors.New("SEC006: sesion invalida")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	var sessionUser, currentUser string

	err := conn.QueryRow(
		ctx,
		`SELECT session_user::text, current_user::text`,
	).Scan(&sessionUser, &currentUser)

	if err != nil {
		return fmt.Errorf(
			"SEC006: comprobar principal: %w", err,
		)
	}

	// Lista inicial restringida a los propietarios
	// de los entornos efimeros verificados.
	//
	// No se habilita aqui un despliegue persistente.
	if sessionUser != currentUser ||
		(sessionUser != "poliredi_owner" &&
			sessionUser != "poliredi") {
		return fmt.Errorf(
			"SEC006: principal PostgreSQL no autorizado: %s",
			sessionUser,
		)
	}

	var acquired bool

	err = conn.QueryRow(
		ctx,
		`SELECT pg_try_advisory_lock($1::bigint)`,
		sec006AdvisoryKey,
	).Scan(&acquired)

	if err != nil {
		return fmt.Errorf(
			"SEC006: adquirir bloqueo: %w", err,
		)
	}

	if !acquired {
		return errMigrationBusy
	}

	session := &migrationSession{
		conn:   conn,
		locked: true,
	}

	defer func() {
		session.locked = false

		// Liberar incluso si el contexto original fue
		// cancelado durante una migracion.
		unlockCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		var released bool

		unlockErr := conn.QueryRow(
			unlockCtx,
			`SELECT pg_advisory_unlock($1::bigint)`,
			sec006AdvisoryKey,
		).Scan(&released)

		if unlockErr != nil || !released {
			result = errors.Join(
				result,
				fmt.Errorf(
					"SEC006: liberar bloqueo: %v, released=%v",
					unlockErr, released,
				),
			)
		}
	}()

	return work(session)
}

// readHistory rechaza una base sin tabla de historial.
// Nunca la crea implicitamente.
func (s *migrationSession) readHistory(
	ctx context.Context,
) ([]appliedRecord, error) {
	if s == nil || !s.locked || s.conn == nil {
		return nil, errors.New(
			"SEC006: bloqueo de migracion requerido",
		)
	}

	if ctx == nil {
		return nil, errors.New("SEC006: contexto ausente")
	}

	rows, err := s.conn.Query(
		ctx,
		`SELECT version, filename, sha256
		 FROM public.sec006_schema_migrations
		 ORDER BY version ASC`,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"%w: %v", errHistoryNotReady, err,
		)
	}
	defer rows.Close()

	var history []appliedRecord

	for rows.Next() {
		var record appliedRecord

		if err := rows.Scan(
			&record.Number,
			&record.Filename,
			&record.SHA256,
		); err != nil {
			return nil, err
		}

		// char(64) puede recibirse con espacios finales.
		record.SHA256 = strings.TrimSpace(
			record.SHA256,
		)

		history = append(history, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return history, nil
}

// checkedMigrationBody valida nuevamente los bytes
// antes de preparar su ejecucion.
func checkedMigrationBody(
	item migration,
	data []byte,
) (string, error) {
	if item.Number < firstMigration ||
		item.Number > lastMigration {
		return "", errors.New(
			"SEC006: version fuera de rango",
		)
	}

	if len(data) != item.Bytes {
		return "", errors.New(
			"SEC006: tamaño SQL diferente",
		)
	}

	checksum := fmt.Sprintf(
		"%x", sha256.Sum256(data),
	)

	if checksum != item.SHA256 {
		return "", errors.New(
			"SEC006: checksum SQL diferente",
		)
	}

	body, err := sqlForManagedTransaction(data)
	if err != nil {
		return "", err
	}

	return body, nil
}

// applyNext exige un historial valido y aplica
// exclusivamente la primera migracion pendiente.
//
// Toda la operacion SQL y el INSERT del historial
// se realizan dentro de la misma transaccion.
//
// Esta funcion NO esta conectada al CLI.
func (s *migrationSession) applyNext(
	ctx context.Context,
	plan []migration,
	item migration,
	data []byte,
) error {
	if s == nil || !s.locked || s.conn == nil {
		return errors.New(
			"SEC006: bloqueo de migracion requerido",
		)
	}

	if ctx == nil {
		return errors.New("SEC006: contexto ausente")
	}

	body, err := checkedMigrationBody(item, data)
	if err != nil {
		return err
	}

	// E3B3C7AB-H2:
	// Toda verificacion y escritura pertenecen
	// a una unica transaccion.
	tx, err := s.conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		return fmt.Errorf(
			"SEC006: iniciar transaccion: %w",
			err,
		)
	}
	defer tx.Rollback(context.Background())

	// Este bloqueo protege el historial contra
	// alteraciones de estructura y escrituras
	// concurrentes hasta COMMIT o ROLLBACK.
	//
	// NOWAIT rechaza conflictos en vez de esperar
	// indefinidamente por otro proceso.
	_, err = tx.Exec(ctx, `
		LOCK TABLE public.sec006_schema_migrations
		IN SHARE ROW EXCLUSIVE MODE NOWAIT
	`)
	if err != nil {
		return fmt.Errorf(
			"SEC006: bloquear historial: %w",
			err,
		)
	}

	// El observador comprueba, en esta misma
	// transaccion:
	// - identidad y propietario
	// - contrato estructural estricto
	// - registros de historial
	// - atributos y membresias de roles
	facts, err := observeAdoptionFactsTx(ctx, tx)
	if err != nil {
		return fmt.Errorf(
			"SEC006: verificar historial antes de escribir: %w",
			err,
		)
	}

	if !facts.HistoryTableFound {
		return fmt.Errorf(
			"%w: tabla SEC-006 ausente",
			errHistoryNotReady,
		)
	}

	history := facts.History

	pending, err := pendingMigrations(
		plan, history,
	)
	if err != nil {
		return fmt.Errorf(
			"SEC006: historial inconsistente: %w", err,
		)
	}

	if len(pending) == 0 {
		return errors.New(
			"SEC006: no existen migraciones pendientes",
		)
	}

	next := pending[0]

	if item.Number != next.Number ||
		item.Filename != next.Filename ||
		item.SHA256 != next.SHA256 {
		return errors.New(
			"SEC006: intento de saltar migracion",
		)
	}

	// Las migraciones contienen multiples sentencias.
	// BEGIN/COMMIT exteriores fueron retirados.
	//
	// El protocolo simple permite ejecutar el cuerpo
	// como una unidad dentro de la transaccion Go.
	_, err = tx.Exec(
		ctx,
		body,
		pgx.QueryExecModeSimpleProtocol,
	)

	if err != nil {
		return fmt.Errorf(
			"SEC006: SQL %04d: %w", item.Number, err,
		)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO public.sec006_schema_migrations
			(version, filename, sha256)
		 VALUES ($1, $2, $3)`,
		item.Number,
		item.Filename,
		item.SHA256,
	)

	if err != nil {
		return fmt.Errorf(
			"SEC006: registrar %04d: %w",
			item.Number, err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"SEC006: confirmar %04d: %w",
			item.Number, err,
		)
	}

	return nil
}

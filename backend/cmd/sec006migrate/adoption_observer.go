package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// observeAdoptionFacts lee el estado real de PostgreSQL.
// No crea objetos, no aplica migraciones y nunca considera
// verificada la linea base por su sola presencia.
//
// El historial debe ser una tabla ordinaria cuyo propietario
// sea el principal de sesion, con columnas y restricciones
// estructurales conocidas.
func observeAdoptionFacts(
	ctx context.Context,
	conn *pgx.Conn,
) (adoptionFacts, error) {
	var facts adoptionFacts

	if ctx == nil || conn == nil {
		return facts, errors.New(
			"SEC006: observacion sin contexto o conexion",
		)
	}

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return facts, err
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	facts, err = observeAdoptionFactsTx(ctx, tx)
	if err != nil {
		return facts, err
	}

	if err := tx.Commit(ctx); err != nil {
		return facts, err
	}

	return facts, nil
}

// observeAdoptionFactsTx usa una transaccion existente.
// No inicia ni confirma transacciones.
func observeAdoptionFactsTx(
	ctx context.Context,
	tx pgx.Tx,
) (adoptionFacts, error) {
	var facts adoptionFacts

	if ctx == nil || tx == nil {
		return facts, errors.New(
			"SEC006: observacion sin transaccion",
		)
	}
	inventory, inventoryErr := observeSEC006RoleInventoryTx(
		ctx, tx,
	)
	if inventoryErr != nil {
		return facts, fmt.Errorf(
			"SEC006: consultar inventario de roles: %w",
			inventoryErr,
		)
	}

	facts.RoleInventory = inventory

	err := tx.QueryRow(ctx, `
		SELECT
			current_database()::text,
			current_setting('server_version_num')::integer
				/ 10000,
			session_user::text,
			current_user::text
	`).Scan(
		&facts.DatabaseName,
		&facts.PostgresMajor,
		&facts.SessionUser,
		&facts.CurrentUser,
	)
	if err != nil {
		return facts, fmt.Errorf(
			"SEC006: consultar identidad: %w", err,
		)
	}

	facts.ClusterRoles = make(map[string]bool)

	names := make([]string, 0, len(sec006ExpectedRoles))

	for _, role := range sec006ExpectedRoles {
		names = append(names, role.Name)
		facts.ClusterRoles[role.Name] = false
	}

	rows, err := tx.Query(ctx, `
		SELECT rolname::text
		FROM pg_catalog.pg_roles
		WHERE rolname = ANY($1::text[])
	`, names)
	if err != nil {
		return facts, err
	}

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return facts, err
		}

		facts.ClusterRoles[name] = true
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return facts, err
	}

	var relationOID uint32
	var relationKind, relationOwner string

	err = tx.QueryRow(ctx, `
		SELECT
			c.oid,
			c.relkind::text,
			pg_catalog.pg_get_userbyid(c.relowner)
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n
		  ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
		  AND c.relname = 'sec006_schema_migrations'
	`).Scan(
		&relationOID,
		&relationKind,
		&relationOwner,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		// Ausencia de historial: observacion valida,
		// pero el preflight la clasificara BLOQUEADO.
		return facts, nil
	}

	if err != nil {
		return facts, err
	}

	if relationKind != "r" {
		return facts, errors.New(
			"SEC006: historial no es tabla ordinaria",
		)
	}

	if relationOwner != facts.SessionUser {
		return facts, errors.New(
			"SEC006: propietario del historial inesperado",
		)
	}

	if err := verifySEC006HistoryContractTx(
		ctx, tx, relationOID,
	); err != nil {
		return facts, err
	}

	if err := verifySEC006HistoryACLTx(
		ctx, tx, relationOID,
	); err != nil {
		return facts, err
	}

	expectedColumns := map[string]string{
		"version":    "integer",
		"filename":   "text",
		"sha256":     "character(64)",
		"applied_at": "timestamp with time zone",
	}

	observedColumns := make(map[string]bool)

	rows, err = tx.Query(ctx, `
		SELECT
			a.attname::text,
			pg_catalog.format_type(
				a.atttypid, a.atttypmod
			),
			a.attnotnull
		FROM pg_catalog.pg_attribute a
		WHERE a.attrelid = $1::oid
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	`, relationOID)
	if err != nil {
		return facts, err
	}

	for rows.Next() {
		var name, dataType string
		var notNull bool

		if err := rows.Scan(
			&name, &dataType, &notNull,
		); err != nil {
			rows.Close()
			return facts, err
		}

		expectedType, known := expectedColumns[name]

		if known && dataType == expectedType && notNull {
			observedColumns[name] = true
		}
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return facts, err
	}

	for name := range expectedColumns {
		if !observedColumns[name] {
			return facts, fmt.Errorf(
				"SEC006: columna de historial invalida: %s",
				name,
			)
		}
	}

	var primaryKey, uniqueFilename bool

	err = tx.QueryRow(ctx, `
		SELECT
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_constraint c
				JOIN pg_catalog.pg_attribute a
				  ON a.attrelid = c.conrelid
				 AND a.attname = 'version'
				WHERE c.conrelid = $1::oid
				  AND c.contype = 'p'
				  AND c.conkey =
					ARRAY[a.attnum]::smallint[]
			),
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_constraint c
				JOIN pg_catalog.pg_attribute a
				  ON a.attrelid = c.conrelid
				 AND a.attname = 'filename'
				WHERE c.conrelid = $1::oid
				  AND c.contype = 'u'
				  AND c.conkey =
					ARRAY[a.attnum]::smallint[]
			)
	`, relationOID).Scan(
		&primaryKey, &uniqueFilename,
	)

	if err != nil {
		return facts, err
	}

	if !primaryKey || !uniqueFilename {
		return facts, errors.New(
			"SEC006: restricciones del historial incompletas",
		)
	}

	rows, err = tx.Query(ctx, `
		SELECT version, filename, sha256
		FROM public.sec006_schema_migrations
		ORDER BY version
	`)
	if err != nil {
		return facts, err
	}

	for rows.Next() {
		var record appliedRecord

		if err := rows.Scan(
			&record.Number,
			&record.Filename,
			&record.SHA256,
		); err != nil {
			rows.Close()
			return facts, err
		}

		record.SHA256 = strings.TrimSpace(
			record.SHA256,
		)

		facts.History = append(
			facts.History, record,
		)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return facts, err
	}

	facts.HistoryTableFound = true

	// Deliberadamente false: la inspeccion de objetos
	// no demuestra una linea base historica certificada.
	facts.BaselineVerified = false

	return facts, nil
}

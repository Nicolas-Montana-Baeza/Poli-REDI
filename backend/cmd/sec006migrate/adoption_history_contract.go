package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type sec006HistoryColumn struct {
	DataType   string
	NotNull    bool
	DefaultSQL string
}

type sec006HistoryConstraint struct {
	Definition string
	Validated  bool
	Deferrable bool
	Deferred   bool
}

// validateSEC006HistoryContract exige la forma canonica
// del historial validada en PostgreSQL 16 y 17.
//
// Esta funcion es pura: no ejecuta SQL.
func validateSEC006HistoryContract(
	columns map[string]sec006HistoryColumn,
	constraints []sec006HistoryConstraint,
) error {
	expectedColumns := map[string]sec006HistoryColumn{
		"version": {
			DataType: "integer",
			NotNull:  true,
		},
		"filename": {
			DataType: "text",
			NotNull:  true,
		},
		"sha256": {
			DataType: "character(64)",
			NotNull:  true,
		},
		"applied_at": {
			DataType:   "timestamp with time zone",
			NotNull:    true,
			DefaultSQL: "now()",
		},
	}

	if len(columns) != len(expectedColumns) {
		return fmt.Errorf(
			"SEC006: historial requiere exactamente %d columnas; observadas %d",
			len(expectedColumns),
			len(columns),
		)
	}

	for name, expected := range expectedColumns {
		actual, exists := columns[name]

		if !exists {
			return fmt.Errorf(
				"SEC006: falta columna %s",
				name,
			)
		}

		if actual != expected {
			return fmt.Errorf(
				"SEC006: columna %s incompatible: %+v",
				name,
				actual,
			)
		}
	}

	expectedConstraints := map[string]bool{
		"PRIMARY KEY (version)":                   true,
		"UNIQUE (filename)":                       true,
		"CHECK (version >= 16 AND version <= 25)": true,
		"CHECK (sha256 ~ '^[0-9a-f]{64}$'::text)": true,
	}

	if len(constraints) != len(expectedConstraints) {
		return fmt.Errorf(
			"SEC006: historial requiere exactamente %d restricciones; observadas %d",
			len(expectedConstraints),
			len(constraints),
		)
	}

	seen := make(map[string]bool)

	for _, constraint := range constraints {
		if !expectedConstraints[constraint.Definition] {
			return fmt.Errorf(
				"SEC006: restriccion inesperada: %s",
				constraint.Definition,
			)
		}

		if seen[constraint.Definition] {
			return fmt.Errorf(
				"SEC006: restriccion duplicada: %s",
				constraint.Definition,
			)
		}

		if !constraint.Validated ||
			constraint.Deferrable ||
			constraint.Deferred {
			return fmt.Errorf(
				"SEC006: restriccion no conforme: %s",
				constraint.Definition,
			)
		}

		seen[constraint.Definition] = true
	}

	for definition := range expectedConstraints {
		if !seen[definition] {
			return fmt.Errorf(
				"SEC006: falta restriccion %s",
				definition,
			)
		}
	}

	return nil
}

// verifySEC006HistoryContractTx lee pg_catalog dentro
// de la transaccion existente del observador.
//
// No inicia transacciones ni modifica objetos.
func verifySEC006HistoryContractTx(
	ctx context.Context,
	tx pgx.Tx,
	relationOID uint32,
) error {
	if ctx == nil || tx == nil || relationOID == 0 {
		return errors.New(
			"SEC006: verificacion de historial sin transaccion u objeto",
		)
	}

	columns := make(map[string]sec006HistoryColumn)

	rows, err := tx.Query(ctx, `
		SELECT
			a.attname::text,
			pg_catalog.format_type(
				a.atttypid,
				a.atttypmod
			),
			a.attnotnull,
			COALESCE(
				pg_catalog.pg_get_expr(
					d.adbin,
					d.adrelid
				),
				''
			)
		FROM pg_catalog.pg_attribute a
		LEFT JOIN pg_catalog.pg_attrdef d
		  ON d.adrelid = a.attrelid
		 AND d.adnum = a.attnum
		WHERE a.attrelid = $1::oid
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		ORDER BY a.attnum
	`, relationOID)

	if err != nil {
		return fmt.Errorf(
			"SEC006: consultar columnas del historial: %w",
			err,
		)
	}

	for rows.Next() {
		var name string
		var column sec006HistoryColumn

		if err := rows.Scan(
			&name,
			&column.DataType,
			&column.NotNull,
			&column.DefaultSQL,
		); err != nil {
			rows.Close()
			return err
		}

		columns[name] = column
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return fmt.Errorf(
			"SEC006: leer columnas del historial: %w",
			err,
		)
	}

	var constraints []sec006HistoryConstraint

	rows, err = tx.Query(ctx, `
		SELECT
			pg_catalog.pg_get_constraintdef(
				c.oid,
				true
			),
			c.convalidated,
			c.condeferrable,
			c.condeferred
		FROM pg_catalog.pg_constraint c
		WHERE c.conrelid = $1::oid
		ORDER BY c.oid
	`, relationOID)

	if err != nil {
		return fmt.Errorf(
			"SEC006: consultar restricciones: %w",
			err,
		)
	}

	for rows.Next() {
		var constraint sec006HistoryConstraint

		if err := rows.Scan(
			&constraint.Definition,
			&constraint.Validated,
			&constraint.Deferrable,
			&constraint.Deferred,
		); err != nil {
			rows.Close()
			return err
		}

		constraints = append(
			constraints,
			constraint,
		)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return fmt.Errorf(
			"SEC006: leer restricciones: %w",
			err,
		)
	}

	if err := validateSEC006HistoryContract(
		columns,
		constraints,
	); err != nil {
		return fmt.Errorf(
			"SEC006: contrato estructural del historial: %w",
			err,
		)
	}

	return nil
}

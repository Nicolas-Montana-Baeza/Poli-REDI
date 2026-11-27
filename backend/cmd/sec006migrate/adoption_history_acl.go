package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// verifySEC006HistoryACLTx valida los permisos explicitos
// de la tabla y de cada columna del historial.
//
// Rechaza cualquier GRANT a un principal distinto del
// propietario, incluido PUBLIC.
//
// La consulta se ejecuta en la transaccion de observacion.
// No modifica privilegios ni autoriza migraciones.
func verifySEC006HistoryACLTx(
	ctx context.Context,
	tx pgx.Tx,
	relationOID uint32,
) error {
	if ctx == nil || tx == nil || relationOID == 0 {
		return errors.New(
			"SEC006: parametros invalidos de ACL del historial",
		)
	}

	var tableGrants, columnGrants int64

	err := tx.QueryRow(ctx, `
		SELECT
			(
				SELECT count(*)
				FROM pg_catalog.aclexplode(
					COALESCE(
						c.relacl,
						pg_catalog.acldefault(
							'r', c.relowner
						)
					)
				) AS acl
				WHERE acl.grantee <> c.relowner
			),
			(
				SELECT count(*)
				FROM pg_catalog.pg_attribute a
				CROSS JOIN LATERAL pg_catalog.aclexplode(
					a.attacl
				) AS acl
				WHERE a.attrelid = c.oid
				  AND a.attnum > 0
				  AND NOT a.attisdropped
				  AND acl.grantee <> c.relowner
			)
		FROM pg_catalog.pg_class c
		WHERE c.oid = $1::oid
		  AND c.relkind = 'r'
	`, relationOID).Scan(&tableGrants, &columnGrants)

	if err != nil {
		return fmt.Errorf(
			"SEC006: inspeccionar ACL del historial: %w",
			err,
		)
	}

	if tableGrants != 0 || columnGrants != 0 {
		return fmt.Errorf(
			"SEC006: historial con privilegios ajenos al propietario"+
				" (tabla=%d, columnas=%d)",
			tableGrants,
			columnGrants,
		)
	}

	return nil
}

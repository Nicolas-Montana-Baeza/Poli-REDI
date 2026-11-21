package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrSEC006AdminBridgeRequired = errors.New(
		"SEC006: rutas administrativas no adaptadas",
	)

	ErrSEC006AdminStartupCheck = errors.New(
		"SEC006: no se pudo verificar compatibilidad",
	)
)

// CheckSEC006AdminStartup impide activar el backend publico
// sobre el esquema endurecido mientras las rutas antiguas
// sigan intentando UPDATE directos.
//
// Esta barrera es temporal: debe sustituirse por una
// comprobacion del bridge real cuando este implementado.
func CheckSEC006AdminStartup(
	ctx context.Context,
	db *sql.DB,
) error {
	if ctx == nil || db == nil {
		return ErrSEC006AdminStartupCheck
	}

	ctx, cancel := context.WithTimeout(
		ctx, 5*time.Second,
	)
	defer cancel()

	const query = `
		SELECT
			to_regprocedure(
				'public.sec006_change_admin_role(integer,integer,boolean,text)'
			) IS NOT NULL
			OR
			to_regprocedure(
				'public.sec006_change_admin_access(integer,integer,boolean,text)'
			) IS NOT NULL
	`

	var hardened bool

	if err := db.QueryRowContext(
		ctx, query,
	).Scan(&hardened); err != nil {
		return ErrSEC006AdminStartupCheck
	}

	if hardened {
		return ErrSEC006AdminBridgeRequired
	}

	return nil
}

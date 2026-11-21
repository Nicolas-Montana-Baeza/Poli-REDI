package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrSEC006BridgeStartupNotReady = errors.New(
	"SEC006: esquema o permisos administrativos no preparados",
)

type sec006BridgeState struct {
	sessionUser      string
	activeUser       string
	roleFunction     bool
	accessFunction   bool
	canWriteRole     bool
	canWriteAccess   bool
	canWriteTenant   bool
	canWriteOID      bool
	canExecuteRole   bool
	canExecuteAccess bool
}

func (s sec006BridgeState) valid() bool {
	return s.sessionUser == "poliredi_app" &&
		s.activeUser == s.sessionUser &&
		s.roleFunction &&
		s.accessFunction &&
		!s.canWriteRole &&
		!s.canWriteAccess &&
		!s.canWriteTenant &&
		!s.canWriteOID &&
		!s.canExecuteRole &&
		!s.canExecuteAccess
}

// CheckSEC006BridgeStartup valida el esquema y los
// privilegios de la conexion publica antes de registrar
// las rutas administrativas mediante adminbridge.
func CheckSEC006BridgeStartup(
	ctx context.Context,
	db *sql.DB,
) error {
	if ctx == nil || db == nil {
		return ErrSEC006BridgeStartupNotReady
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
SELECT
    session_user::text,
    current_user::text,
    to_regprocedure(
        'public.sec006_change_admin_role_snapshot(integer,integer,boolean,text)'
    ) IS NOT NULL,
    to_regprocedure(
        'public.sec006_change_admin_access_snapshot(integer,integer,boolean,text)'
    ) IS NOT NULL,
    has_column_privilege(current_user, 'public.users', 'is_admin', 'UPDATE'),
    has_column_privilege(current_user, 'public.users', 'is_blocked', 'UPDATE'),
    has_column_privilege(current_user, 'public.users', 'tenant_id', 'UPDATE'),
    has_column_privilege(current_user, 'public.users', 'entra_oid', 'UPDATE'),
    COALESCE(
        has_function_privilege(
            current_user,
            to_regprocedure(
                'public.sec006_change_admin_role_snapshot(integer,integer,boolean,text)'
            ),
            'EXECUTE'
        ), false
    ),
    COALESCE(
        has_function_privilege(
            current_user,
            to_regprocedure(
                'public.sec006_change_admin_access_snapshot(integer,integer,boolean,text)'
            ),
            'EXECUTE'
        ), false
    )
`

	var state sec006BridgeState

	err := db.QueryRowContext(ctx, query).Scan(
		&state.sessionUser,
		&state.activeUser,
		&state.roleFunction,
		&state.accessFunction,
		&state.canWriteRole,
		&state.canWriteAccess,
		&state.canWriteTenant,
		&state.canWriteOID,
		&state.canExecuteRole,
		&state.canExecuteAccess,
	)

	if err != nil || !state.valid() {
		return ErrSEC006BridgeStartupNotReady
	}

	return nil
}

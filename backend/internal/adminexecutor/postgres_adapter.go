package adminexecutor

import (
	"context"
	"database/sql"

	"poli-redi-api/internal/repositories"
)

const (
	executorLoginRole = "poliredi_admin_executor_login"
	executorReadRole  = "poliredi_admin_executor"
	executorWriteRole = "poliredi_admin_operator"

	sqlChangeAdminRole = `
		SELECT public.sec006_change_admin_role(
			$1::integer, $2::integer, $3::boolean, $4::text
		)`

	sqlChangeAdminAccess = `
		SELECT public.sec006_change_admin_access(
			$1::integer, $2::integer, $3::boolean, $4::text
		)`
)

// Estos adaptadores NO crean conexiones ni leen DATABASE_URL.
// El proceso aislado sera responsable de proporcionar el pool.
type PostgresDirectory struct {
	db *sql.DB
}

type PostgresOperator struct {
	db *sql.DB
}

var (
	_ Directory = (*PostgresDirectory)(nil)
	_ Operator  = (*PostgresOperator)(nil)
)

func NewPostgresDirectory(
	db *sql.DB,
) (*PostgresDirectory, error) {
	if db == nil {
		return nil, ErrUnavailable
	}
	return &PostgresDirectory{db: db}, nil
}

func NewPostgresOperator(
	db *sql.DB,
) (*PostgresOperator, error) {
	if db == nil {
		return nil, ErrUnavailable
	}
	return &PostgresOperator{db: db}, nil
}

// Cada operacion comprueba la identidad real de la conexion.
// Comprobar session_user fuera de la transaccion no bastaria,
// porque un pool puede usar conexiones distintas.
func beginCheckedTransaction(
	ctx context.Context,
	db *sql.DB,
	options *sql.TxOptions,
) (*sql.Tx, error) {
	if ctx == nil || ctx.Err() != nil || db == nil {
		return nil, ErrUnavailable
	}

	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return nil, ErrUnavailable
	}

	var sessionUser, currentUser string

	err = tx.QueryRowContext(
		ctx,
		"SELECT session_user::text, current_user::text",
	).Scan(&sessionUser, &currentUser)

	if err != nil ||
		sessionUser != executorLoginRole ||
		currentUser != executorLoginRole {
		_ = tx.Rollback()
		return nil, ErrUnavailable
	}

	return tx, nil
}

func activateTransactionRole(
	ctx context.Context,
	tx *sql.Tx,
	role string,
) error {
	if ctx == nil || ctx.Err() != nil || tx == nil {
		return ErrUnavailable
	}

	// Nunca interpolar un nombre de rol proporcionado
	// por un cliente HTTP ni por una variable de entorno.
	var statement string

	switch role {
	case executorReadRole:
		statement = "SET LOCAL ROLE poliredi_admin_executor"
	case executorWriteRole:
		statement = "SET LOCAL ROLE poliredi_admin_operator"
	default:
		return ErrUnavailable
	}

	if _, err := tx.ExecContext(
		ctx,
		statement,
	); err != nil {
		return ErrUnavailable
	}

	var sessionUser, currentUser string

	if err := tx.QueryRowContext(
		ctx,
		"SELECT session_user::text, current_user::text",
	).Scan(&sessionUser, &currentUser); err != nil {
		return ErrUnavailable
	}

	if sessionUser != executorLoginRole ||
		currentUser != role {
		return ErrUnavailable
	}

	return nil
}

func (d *PostgresDirectory) FindByIdentity(
	ctx context.Context,
	tenantID, oid string,
) (User, error) {
	var user User

	if d == nil || d.db == nil {
		return user, ErrUnavailable
	}

	tenantID, oid, err :=
		repositories.NormalizeEntraIdentity(tenantID, oid)
	if err != nil {
		return user, ErrUnavailable
	}

	tx, err := beginCheckedTransaction(
		ctx,
		d.db,
		&sql.TxOptions{ReadOnly: true},
	)
	if err != nil {
		return user, err
	}
	defer tx.Rollback()

	if err := activateTransactionRole(
		ctx, tx, executorReadRole,
	); err != nil {
		return User{}, err
	}

	err = tx.QueryRowContext(
		ctx,
		`SELECT
			id,
			tenant_id,
			entra_oid,
			is_admin,
			is_blocked
		 FROM public.users
		 WHERE tenant_id = $1
		   AND entra_oid = $2`,
		tenantID, oid,
	).Scan(
		&user.ID,
		&user.TenantID,
		&user.OID,
		&user.IsAdmin,
		&user.IsBlocked,
	)

	if err != nil || user.ID <= 0 ||
		user.TenantID != tenantID ||
		user.OID != oid {
		return User{}, ErrUnavailable
	}

	if err := tx.Commit(); err != nil {
		return User{}, ErrUnavailable
	}

	return user, nil
}

func (p *PostgresOperator) change(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
	query string,
) (int64, error) {
	if p == nil || p.db == nil ||
		actorID <= 0 || targetID <= 0 ||
		actorID == targetID {
		return 0, ErrUnavailable
	}

	if query != sqlChangeAdminRole &&
		query != sqlChangeAdminAccess {
		return 0, ErrUnavailable
	}

	tx, err := beginCheckedTransaction(
		ctx,
		p.db,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if err := activateTransactionRole(
		ctx, tx, executorWriteRole,
	); err != nil {
		return 0, err
	}

	var auditID int64

	if err := tx.QueryRowContext(
		ctx,
		query,
		actorID,
		targetID,
		state,
		reason,
	).Scan(&auditID); err != nil {
		return 0, ErrUnavailable
	}

	if auditID <= 0 {
		return 0, ErrUnavailable
	}

	if err := tx.Commit(); err != nil {
		return 0, ErrUnavailable
	}

	return auditID, nil
}

func (p *PostgresOperator) ChangeRole(
	ctx context.Context,
	actorID, targetID int,
	grant bool,
	reason string,
) (int64, error) {
	return p.change(
		ctx,
		actorID,
		targetID,
		grant,
		reason,
		sqlChangeAdminRole,
	)
}

func (p *PostgresOperator) ChangeAccess(
	ctx context.Context,
	actorID, targetID int,
	blocked bool,
	reason string,
) (int64, error) {
	return p.change(
		ctx,
		actorID,
		targetID,
		blocked,
		reason,
		sqlChangeAdminAccess,
	)
}

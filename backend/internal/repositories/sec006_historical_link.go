package repositories

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"

	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrSEC006LinkInvalidRequest = errors.New(
		"solicitud de vinculacion invalida",
	)
	ErrSEC006LinkUnauthorized = errors.New(
		"administradores no autorizados",
	)
	ErrSEC006LinkApprovalInvalid = errors.New(
		"aprobacion inexistente, vencida o incompatible",
	)
	ErrSEC006LinkNotFound = errors.New(
		"usuario historico no encontrado",
	)
	ErrSEC006LinkConflict = errors.New(
		"la identidad o cuenta ya esta vinculada",
	)
)

func sec006ValidApprovalReference(value string) bool {
	if len(value) < 8 || len(value) > 120 {
		return false
	}

	for _, ch := range value {
		valid := (ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') ||
			ch == '-' || ch == '_' || ch == '.'

		if !valid {
			return false
		}
	}

	return true
}

func sec006ClassifyLinkError(err error) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "40001", "40P01", "P0604":
			return ErrSEC006LinkConflict
		case "P0601":
			return ErrSEC006LinkApprovalInvalid
		case "P0602":
			return ErrSEC006LinkUnauthorized
		case "P0603":
			return ErrSEC006LinkNotFound
		}
	}

	return err
}

type sec006LinkApproval struct {
	TargetID   int
	ApproverID int
	TenantID   string
	OID        string
	Reason     string
}

// LinkHistoricalEntraIdentity vincula una cuenta historica
// exclusivamente cuando existe una aprobacion institucional.
//
// actorID debe provenir de una identidad autenticada,
// nunca de un campo controlado por el cliente.
//
// No modifica email, RUT, roles, bloqueos ni reservas.
// No debe exponerse como endpoint sin controles adicionales.
func LinkHistoricalEntraIdentity(
	actorID, targetID int,
	approvalReference string,
) (*models.LocalAuthUser, error) {
	approvalReference = strings.TrimSpace(
		approvalReference,
	)

	if actorID <= 0 ||
		targetID <= 0 ||
		actorID == targetID ||
		!sec006ValidApprovalReference(approvalReference) {
		return nil, ErrSEC006LinkInvalidRequest
	}

	ctx := context.Background()

	tx, err := database.DB.BeginTx(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		return nil, sec006ClassifyLinkError(err)
	}
	defer tx.Rollback()

	var approval sec006LinkApproval

	// El rol runtime solo puede consultar aprobaciones.
	// La vigencia se comprueba con el reloj PostgreSQL.
	err = tx.QueryRowContext(ctx, `
		SELECT
			target_user_id,
			approved_by_user_id,
			tenant_id::text,
			entra_oid::text,
			reason
		FROM user_identity_link_approvals
		WHERE approval_reference = $1
		  AND expires_at > clock_timestamp()
	`, approvalReference).Scan(
		&approval.TargetID,
		&approval.ApproverID,
		&approval.TenantID,
		&approval.OID,
		&approval.Reason,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSEC006LinkApprovalInvalid
	}
	if err != nil {
		return nil, sec006ClassifyLinkError(err)
	}

	if approval.TargetID != targetID ||
		approval.ApproverID <= 0 ||
		approval.ApproverID == actorID ||
		approval.ApproverID == targetID {
		return nil, ErrSEC006LinkApprovalInvalid
	}

	// Bloquear filas siempre en orden estable.
	// Esto reduce conflictos entre operaciones concurrentes.
	ids := []int{
		actorID,
		approval.ApproverID,
		targetID,
	}
	sort.Ints(ids)

	for _, id := range ids {
		var isAdmin, isBlocked bool
		var tenant, oid sql.NullString

		err := tx.QueryRowContext(ctx, `
			SELECT
				is_admin,
				is_blocked,
				tenant_id,
				entra_oid
			FROM users
			WHERE id = $1
			FOR UPDATE
		`, id).Scan(
			&isAdmin,
			&isBlocked,
			&tenant,
			&oid,
		)

		if errors.Is(err, sql.ErrNoRows) {
			if id == targetID {
				return nil, ErrSEC006LinkNotFound
			}
			return nil, ErrSEC006LinkUnauthorized
		}
		if err != nil {
			return nil, sec006ClassifyLinkError(err)
		}

		if id == actorID || id == approval.ApproverID {
			if !isAdmin || isBlocked {
				return nil, ErrSEC006LinkUnauthorized
			}
		}

		if id == targetID {
			if tenant.Valid || oid.Valid {
				return nil, ErrSEC006LinkConflict
			}
		}
	}

	// La identidad no puede pertenecer a otra cuenta.
	var occupiedID int

	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM users
		WHERE tenant_id = $1
		  AND entra_oid = $2
	`, approval.TenantID, approval.OID).Scan(&occupiedID)

	switch {
	case err == nil:
		return nil, ErrSEC006LinkConflict
	case !errors.Is(err, sql.ErrNoRows):
		return nil, sec006ClassifyLinkError(err)
	}

	// La funcion PostgreSQL actualiza identidad y auditoria
	// conjuntamente, usando los privilegios de su propietario.
	var auditID int64
	err = tx.QueryRowContext(ctx, `
		SELECT public.sec006_apply_historical_identity_link(
			$1, $2, $3
		)
	`, actorID, targetID, approvalReference).Scan(&auditID)

	if err != nil {
		return nil, sec006ClassifyLinkError(err)
	}
	if auditID <= 0 {
		return nil, ErrSEC006LinkConflict
	}

	var user models.LocalAuthUser

	// Leer el resultado dentro de la transaccion.
	err = tx.QueryRowContext(ctx, `
		SELECT
			id,
			email,
			full_name,
			COALESCE(rut, ''),
			is_admin,
			is_blocked,
			COALESCE(entra_oid, ''),
			COALESCE(tenant_id, '')
		FROM users
		WHERE id = $1
	`, targetID).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.RUT,
		&user.IsAdmin,
		&user.IsBlocked,
		&user.OID,
		&user.TenantID,
	)

	if err != nil {
		return nil, sec006ClassifyLinkError(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, sec006ClassifyLinkError(err)
	}

	return &user, nil
}

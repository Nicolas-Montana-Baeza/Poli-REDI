package adminexecutor

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

const maxAtomicSnapshotBytes = 65536

const (
	sqlChangeAdminRoleSnapshot = `
		SELECT public.sec006_change_admin_role_snapshot(
			$1::integer, $2::integer, $3::boolean, $4::text
		)`

	sqlChangeAdminAccessSnapshot = `
		SELECT public.sec006_change_admin_access_snapshot(
			$1::integer, $2::integer, $3::boolean, $4::text
		)`
)

// AtomicOperator devuelve la respuesta completa de una
// operacion confirmada, sin requerir otra consulta SQL.
type AtomicOperator interface {
	ChangeRoleSnapshot(
		ctx context.Context,
		actorID, targetID int,
		grant bool,
		reason string,
	) (models.AdminUserRoleResult, error)

	ChangeAccessSnapshot(
		ctx context.Context,
		actorID, targetID int,
		blocked bool,
		reason string,
	) (models.AdminUserAccessResult, error)
}

var _ AtomicOperator = (*PostgresOperator)(nil)

func validAtomicReason(reason string) bool {
	length := utf8.RuneCountInString(reason)

	return utf8.ValidString(reason) &&
		reason == strings.TrimSpace(reason) &&
		length >= 5 && length <= 500 &&
		!strings.ContainsRune(reason, '\x00')
}

func decodeAtomicSnapshot(
	data []byte,
	result any,
) error {
	if len(data) == 0 ||
		len(data) > maxAtomicSnapshotBytes {
		return ErrUnavailable
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(result); err != nil {
		return ErrUnavailable
	}

	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return ErrUnavailable
	}

	return nil
}

func validateRoleSnapshot(
	result models.AdminUserRoleResult,
	actorID, targetID int,
	state bool,
	reason string,
) error {
	audit := result.Audit

	if result.User.ID != targetID ||
		result.User.IsAdmin != state ||
		audit.ID <= 0 ||
		audit.TargetUserID != targetID ||
		audit.ActorUserID != actorID ||
		actorID <= 0 ||
		actorID == targetID ||
		audit.PreviousIsAdmin == state ||
		audit.NewIsAdmin != state ||
		audit.Reason != reason ||
		audit.ChangedAt.IsZero() {
		return ErrUnavailable
	}

	return nil
}

func validateAccessSnapshot(
	result models.AdminUserAccessResult,
	actorID, targetID int,
	state bool,
	reason string,
) error {
	audit := result.Audit

	if result.User.ID != targetID ||
		result.User.IsBlocked != state ||
		audit.ID <= 0 ||
		audit.TargetUserID != targetID ||
		audit.ActorUserID != actorID ||
		actorID <= 0 ||
		actorID == targetID ||
		audit.PreviousIsBlocked == state ||
		audit.NewIsBlocked != state ||
		audit.Reason != reason ||
		audit.ChangedAt.IsZero() {
		return ErrUnavailable
	}

	return nil
}

// changeAtomic ejecuta y valida el snapshot ANTES del COMMIT.
// Cualquier fallo anterior al COMMIT ocasiona rollback.
//
// Si falla COMMIT, el resultado puede ser incierto: no
// se realiza un reintento automatico.
func (p *PostgresOperator) changeAtomic(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
	query string,
	validate func([]byte) error,
) error {
	if p == nil || p.db == nil ||
		ctx == nil || ctx.Err() != nil ||
		actorID <= 0 || targetID <= 0 ||
		actorID == targetID ||
		!validAtomicReason(reason) ||
		validate == nil {
		return ErrUnavailable
	}

	if query != sqlChangeAdminRoleSnapshot &&
		query != sqlChangeAdminAccessSnapshot {
		return ErrUnavailable
	}

	tx, err := beginCheckedTransaction(
		ctx,
		p.db,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		return ErrUnavailable
	}
	defer tx.Rollback()

	if err := activateTransactionRole(
		ctx, tx, executorWriteRole,
	); err != nil {
		return ErrUnavailable
	}

	var snapshot []byte

	err = tx.QueryRowContext(
		ctx,
		query,
		actorID,
		targetID,
		state,
		reason,
	).Scan(&snapshot)

	if err != nil {
		return classifyAtomicAdminDBError(err)
	}

	// Validacion dentro de la transaccion.
	// Una respuesta incompleta o inconsistente impide COMMIT.
	if err := validate(snapshot); err != nil {
		return ErrUnavailable
	}

	if err := tx.Commit(); err != nil {
		// Solo errores PostgreSQL conocidos se clasifican.
		// Un error de red permanece como resultado incierto.
		return classifyAtomicAdminDBError(err)
	}

	return nil
}

func (p *PostgresOperator) ChangeRoleSnapshot(
	ctx context.Context,
	actorID, targetID int,
	grant bool,
	reason string,
) (models.AdminUserRoleResult, error) {
	var result models.AdminUserRoleResult

	err := p.changeAtomic(
		ctx,
		actorID, targetID, grant, reason,
		sqlChangeAdminRoleSnapshot,
		func(data []byte) error {
			if err := decodeAtomicSnapshot(
				data, &result,
			); err != nil {
				return err
			}

			return validateRoleSnapshot(
				result,
				actorID, targetID, grant, reason,
			)
		},
	)

	if err != nil {
		return models.AdminUserRoleResult{}, sanitizeAtomicError(err)
	}

	return result, nil
}

func (p *PostgresOperator) ChangeAccessSnapshot(
	ctx context.Context,
	actorID, targetID int,
	blocked bool,
	reason string,
) (models.AdminUserAccessResult, error) {
	var result models.AdminUserAccessResult

	err := p.changeAtomic(
		ctx,
		actorID, targetID, blocked, reason,
		sqlChangeAdminAccessSnapshot,
		func(data []byte) error {
			if err := decodeAtomicSnapshot(
				data, &result,
			); err != nil {
				return err
			}

			return validateAccessSnapshot(
				result,
				actorID, targetID, blocked, reason,
			)
		},
	)

	if err != nil {
		return models.AdminUserAccessResult{}, sanitizeAtomicError(err)
	}

	return result, nil
}

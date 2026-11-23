package adminexecutor

import (
	"context"
	"database/sql"
	"strings"

	"poli-redi-api/internal/models"
)

var _ REP002Operator = (*PostgresOperator)(nil)

const sqlREP002Create = `
	SELECT public.rep002_create_infraction_snapshot(
		$1::integer,
		$2::integer,
		$3::integer,
		$4::text
	)
`

const sqlREP002List = `
	SELECT public.rep002_list_infractions_snapshot(
		$1::integer,
		$2::integer
	)
`

func validREP002Snapshot(
	item models.AdminInfraction,
	actorID, targetID int,
	request models.AdminCreateInfractionRequest,
) bool {
	if item.ID <= 0 ||
		item.TargetUserID != targetID ||
		item.ActorUserID != actorID ||
		item.Reason != request.Reason ||
		item.CreatedAt.IsZero() {
		return false
	}

	if (item.ReservationID == nil) !=
		(request.ReservationID == nil) {
		return false
	}

	return request.ReservationID == nil ||
		*item.ReservationID == *request.ReservationID
}

func (p *PostgresOperator) CreateInfraction(
	ctx context.Context,
	actorID, targetID int,
	request models.AdminCreateInfractionRequest,
) (models.AdminInfraction, error) {
	empty := models.AdminInfraction{}

	request.Reason = strings.TrimSpace(request.Reason)

	if p == nil || p.db == nil ||
		actorID <= 0 || targetID <= 0 ||
		actorID == targetID ||
		!validREP002Reason(request.Reason) ||
		(request.ReservationID != nil &&
			*request.ReservationID <= 0) {
		return empty, ErrInvalidRequest
	}

	tx, err := beginCheckedTransaction(
		ctx,
		p.db,
		&sql.TxOptions{
			Isolation: sql.LevelSerializable,
		},
	)
	if err != nil {
		return empty, ErrUnavailable
	}
	defer tx.Rollback()

	if err := activateTransactionRole(
		ctx, tx, executorWriteRole,
	); err != nil {
		return empty, ErrUnavailable
	}

	var reservationID any
	if request.ReservationID != nil {
		reservationID = *request.ReservationID
	}

	var raw []byte

	err = tx.QueryRowContext(
		ctx,
		sqlREP002Create,
		actorID,
		targetID,
		reservationID,
		request.Reason,
	).Scan(&raw)

	if err != nil {
		return empty, ErrUnavailable
	}

	var result models.AdminInfraction

	if err := decodeAtomicSnapshot(
		raw, &result,
	); err != nil {
		return empty, ErrUnavailable
	}

	if !validREP002Snapshot(
		result, actorID, targetID, request,
	) {
		return empty, ErrUnavailable
	}

	if err := tx.Commit(); err != nil {
		// El resultado de COMMIT puede ser incierto.
		// No se intenta repetir la escritura.
		return empty, ErrUnavailable
	}

	return result, nil
}

func (p *PostgresOperator) ListInfractions(
	ctx context.Context,
	actorID, targetID int,
) ([]models.AdminInfraction, error) {
	if p == nil || p.db == nil ||
		actorID <= 0 || targetID <= 0 ||
		actorID == targetID {
		return nil, ErrInvalidRequest
	}

	tx, err := beginCheckedTransaction(
		ctx,
		p.db,
		&sql.TxOptions{ReadOnly: true},
	)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer tx.Rollback()

	if err := activateTransactionRole(
		ctx, tx, executorReadRole,
	); err != nil {
		return nil, ErrUnavailable
	}

	var raw []byte

	err = tx.QueryRowContext(
		ctx,
		sqlREP002List,
		actorID,
		targetID,
	).Scan(&raw)

	if err != nil {
		return nil, ErrUnavailable
	}

	var result []models.AdminInfraction

	if err := decodeAtomicSnapshot(
		raw, &result,
	); err != nil {
		return nil, ErrUnavailable
	}

	for _, item := range result {
		if item.ID <= 0 ||
			item.TargetUserID != targetID ||
			item.ActorUserID <= 0 ||
			item.CreatedAt.IsZero() {
			return nil, ErrUnavailable
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, ErrUnavailable
	}

	if result == nil {
		return []models.AdminInfraction{}, nil
	}

	return result, nil
}

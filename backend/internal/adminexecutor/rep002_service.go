package adminexecutor

import (
	"context"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

// Contrato opcional para preservar Operator y AtomicOperator.
// Sin implementación PostgreSQL, las operaciones fallan cerradas.
type REP002Operator interface {
	CreateInfraction(
		context.Context, int, int,
		models.AdminCreateInfractionRequest,
	) (models.AdminInfraction, error)

	ListInfractions(
		context.Context, int, int,
	) ([]models.AdminInfraction, error)
}

func validREP002Reason(reason string) bool {
	n := utf8.RuneCountInString(reason)
	return utf8.ValidString(reason) &&
		n >= 10 && n <= 2000 &&
		!strings.ContainsRune(reason, '\x00')
}

func (s *Service) rep002Authorize(
	ctx context.Context,
	token string,
	targetID int,
) (int, REP002Operator, error) {
	// authorize valida el JWT delegado, el tenant, el OID,
	// el administrador actual y el bloqueo de su cuenta.
	actorID, _, err := s.authorize(
		ctx, token,
		Request{
			TargetID: targetID,
			Reason:   "REP002_AUTHORIZATION",
		},
	)
	if err != nil {
		return 0, nil, err
	}

	operator, ok := s.operator.(REP002Operator)
	if !ok || operator == nil {
		return 0, nil, ErrUnavailable
	}

	return actorID, operator, nil
}

func (s *Service) CreateInfraction(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminCreateInfractionRequest,
) (models.AdminInfraction, error) {
	empty := models.AdminInfraction{}
	request.Reason = strings.TrimSpace(request.Reason)

	if targetID <= 0 ||
		!validREP002Reason(request.Reason) ||
		(request.ReservationID != nil &&
			*request.ReservationID <= 0) {
		return empty, ErrInvalidRequest
	}

	actorID, operator, err := s.rep002Authorize(
		ctx, token, targetID,
	)
	if err != nil {
		return empty, err
	}

	result, err := operator.CreateInfraction(
		ctx, actorID, targetID, request,
	)
	if err != nil {
		return empty, ErrUnavailable
	}

	if result.ID <= 0 ||
		result.TargetUserID != targetID ||
		result.ActorUserID != actorID ||
		result.Reason != request.Reason ||
		result.CreatedAt.IsZero() ||
		(result.ReservationID == nil) !=
			(request.ReservationID == nil) {
		return empty, ErrUnavailable
	}

	if request.ReservationID != nil &&
		*result.ReservationID != *request.ReservationID {
		return empty, ErrUnavailable
	}

	return result, nil
}

func (s *Service) ListInfractions(
	ctx context.Context,
	token string,
	targetID int,
) ([]models.AdminInfraction, error) {
	actorID, operator, err := s.rep002Authorize(
		ctx, token, targetID,
	)
	if err != nil {
		return nil, err
	}

	result, err := operator.ListInfractions(
		ctx, actorID, targetID,
	)
	if err != nil {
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

	if result == nil {
		return []models.AdminInfraction{}, nil
	}

	return result, nil
}

package adminexecutor

import (
	"context"

	"poli-redi-api/internal/models"
)

// atomicOperator exige soporte transaccional completo.
// No existe fallback a los metodos antiguos que solo
// devuelven el identificador de auditoria.
func (s *Service) atomicOperator() (AtomicOperator, error) {
	if s == nil || s.operator == nil {
		return nil, ErrUnavailable
	}

	operator, ok := s.operator.(AtomicOperator)
	if !ok || operator == nil {
		return nil, ErrUnavailable
	}

	return operator, nil
}

// ChangeRoleSnapshot devuelve un resultado cuya transaccion
// ya fue confirmada por el operador PostgreSQL.
//
// El actorID se obtiene exclusivamente del JWT validado.
func (s *Service) ChangeRoleSnapshot(
	ctx context.Context,
	token string,
	request Request,
) (models.AdminUserRoleResult, error) {
	empty := models.AdminUserRoleResult{}

	operator, err := s.atomicOperator()
	if err != nil {
		return empty, ErrUnavailable
	}

	actorID, reason, err := s.authorize(
		ctx, token, request,
	)
	if err != nil {
		return empty, err
	}

	result, err := operator.ChangeRoleSnapshot(
		ctx,
		actorID,
		request.TargetID,
		request.State,
		reason,
	)
	if err != nil {
		return empty, sanitizeAtomicError(err)
	}

	// Defensa adicional. La validacion principal del
	// PostgresOperator ocurre ANTES del COMMIT.
	if err := validateRoleSnapshot(
		result,
		actorID,
		request.TargetID,
		request.State,
		reason,
	); err != nil {
		return empty, ErrUnavailable
	}

	return result, nil
}

// ChangeAccessSnapshot conserva la misma frontera
// de autorizacion para bloqueo y desbloqueo.
func (s *Service) ChangeAccessSnapshot(
	ctx context.Context,
	token string,
	request Request,
) (models.AdminUserAccessResult, error) {
	empty := models.AdminUserAccessResult{}

	operator, err := s.atomicOperator()
	if err != nil {
		return empty, ErrUnavailable
	}

	actorID, reason, err := s.authorize(
		ctx, token, request,
	)
	if err != nil {
		return empty, err
	}

	result, err := operator.ChangeAccessSnapshot(
		ctx,
		actorID,
		request.TargetID,
		request.State,
		reason,
	)
	if err != nil {
		return empty, sanitizeAtomicError(err)
	}

	if err := validateAccessSnapshot(
		result,
		actorID,
		request.TargetID,
		request.State,
		reason,
	); err != nil {
		return empty, ErrUnavailable
	}

	return result, nil
}

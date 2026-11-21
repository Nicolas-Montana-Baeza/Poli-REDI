package adminexecutor

import (
	"context"
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/repositories"
)

var (
	ErrUnavailable     = errors.New("ejecutor administrativo no disponible")
	ErrUnauthenticated = errors.New("identidad institucional no autenticada")
	ErrForbidden       = errors.New("operacion administrativa no autorizada")
	ErrInvalidRequest  = errors.New("solicitud administrativa invalida")
)

// Identity representa una identidad entregada por un verificador
// institucional. NO debe construirse directamente desde JSON HTTP.
type Identity struct {
	TenantID string
	OID      string
}

type User struct {
	ID        int
	TenantID  string
	OID       string
	IsAdmin   bool
	IsBlocked bool
}

// Verifier debe validar criptograficamente firma, issuer,
// audience, expiracion y tenant. La implementacion real
// todavia NO forma parte de S5D4B2A.
type Verifier interface {
	Verify(ctx context.Context, token string) (Identity, error)
}

// Directory busca por identidad externa, nunca por email.
type Directory interface {
	FindByIdentity(
		ctx context.Context,
		tenantID, oid string,
	) (User, error)
}

// Operator sera implementado mediante un proceso y una
// conexion independientes del pool poliredi_app.
type Operator interface {
	ChangeRole(
		ctx context.Context,
		actorID, targetID int,
		grant bool,
		reason string,
	) (int64, error)

	ChangeAccess(
		ctx context.Context,
		actorID, targetID int,
		blocked bool,
		reason string,
	) (int64, error)
}

type Request struct {
	TargetID int
	State    bool
	Reason   string
}

type Service struct {
	tenantID string
	verifier Verifier
	users    Directory
	operator Operator
}

func New(
	tenantID string,
	verifier Verifier,
	users Directory,
	operator Operator,
) (*Service, error) {
	tenant, err := repositories.NormalizeEntraTenantID(tenantID)
	if err != nil || verifier == nil ||
		users == nil || operator == nil {
		return nil, ErrUnavailable
	}

	return &Service{
		tenantID: tenant,
		verifier: verifier,
		users:    users,
		operator: operator,
	}, nil
}

func (s *Service) authorize(
	ctx context.Context,
	token string,
	request Request,
) (int, string, error) {
	if s == nil ||
		s.verifier == nil ||
		s.users == nil ||
		s.operator == nil {
		return 0, "", ErrUnavailable
	}

	// El ejecutor privilegiado nunca admite autenticacion DEV.
	if strings.EqualFold(
		strings.TrimSpace(os.Getenv("DEV_AUTH_ENABLED")),
		"true",
	) {
		return 0, "", ErrForbidden
	}

	if strings.TrimSpace(token) == "" {
		return 0, "", ErrUnauthenticated
	}

	reason := strings.TrimSpace(request.Reason)
	count := utf8.RuneCountInString(reason)

	if request.TargetID <= 0 || count < 5 || count > 500 {
		return 0, "", ErrInvalidRequest
	}

	// El caller no entrega actorID.
	identity, err := s.verifier.Verify(ctx, token)
	if err != nil {
		return 0, "", ErrUnauthenticated
	}

	tenant, oid, err := repositories.NormalizeEntraIdentity(
		identity.TenantID, identity.OID,
	)
	if err != nil || tenant != s.tenantID {
		return 0, "", ErrForbidden
	}

	// Relectura obligatoria del estado actual.
	user, err := s.users.FindByIdentity(ctx, tenant, oid)
	if err != nil {
		return 0, "", ErrForbidden
	}

	storedTenant, storedOID, err :=
		repositories.NormalizeEntraIdentity(
			user.TenantID, user.OID,
		)

	if err != nil ||
		storedTenant != tenant ||
		storedOID != oid ||
		user.ID <= 0 ||
		!user.IsAdmin ||
		user.IsBlocked ||
		user.ID == request.TargetID {
		return 0, "", ErrForbidden
	}

	return user.ID, reason, nil
}

func (s *Service) ChangeRole(
	ctx context.Context,
	token string,
	request Request,
) (int64, error) {
	actorID, reason, err := s.authorize(ctx, token, request)
	if err != nil {
		return 0, err
	}

	id, err := s.operator.ChangeRole(
		ctx, actorID, request.TargetID,
		request.State, reason,
	)
	if err != nil {
		return 0, ErrUnavailable
	}

	return id, nil
}

func (s *Service) ChangeAccess(
	ctx context.Context,
	token string,
	request Request,
) (int64, error) {
	actorID, reason, err := s.authorize(ctx, token, request)
	if err != nil {
		return 0, err
	}

	id, err := s.operator.ChangeAccess(
		ctx, actorID, request.TargetID,
		request.State, reason,
	)
	if err != nil {
		return 0, ErrUnavailable
	}

	return id, nil
}

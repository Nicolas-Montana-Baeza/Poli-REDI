package adminexecutor

import (
	"context"
	"errors"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

const (
	d2c3Tenant = "a0000000-0000-4000-8000-0000000024a1"
	d2c3OID    = "b0000000-0000-4000-8000-0000000024a1"
)

type d2c3Verifier struct{}

func (d2c3Verifier) Verify(
	ctx context.Context,
	token string,
) (Identity, error) {
	if token != "token-B" {
		return Identity{}, ErrUnauthenticated
	}
	return Identity{
		TenantID: d2c3Tenant,
		OID:      d2c3OID,
	}, nil
}

type d2c3Directory struct {
	blocked bool
}

func (d d2c3Directory) FindByIdentity(
	ctx context.Context,
	tenantID, oid string,
) (User, error) {
	if tenantID != d2c3Tenant || oid != d2c3OID {
		return User{}, ErrUnavailable
	}

	return User{
		ID:        7,
		TenantID:  tenantID,
		OID:       oid,
		IsAdmin:   true,
		IsBlocked: d.blocked,
	}, nil
}

type d2c3Operator struct {
	legacyCalls int
	roleCalls   int
	accessCalls int
	malformed   bool
}

func (o *d2c3Operator) ChangeRole(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (int64, error) {
	o.legacyCalls++
	return 0, ErrUnavailable
}

func (o *d2c3Operator) ChangeAccess(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (int64, error) {
	o.legacyCalls++
	return 0, ErrUnavailable
}

func (o *d2c3Operator) ChangeRoleSnapshot(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (models.AdminUserRoleResult, error) {
	o.roleCalls++

	result := models.AdminUserRoleResult{
		User: models.LocalAuthUser{
			ID:      targetID,
			IsAdmin: state,
		},
		Audit: models.UserRoleAudit{
			ID:              301,
			ActorUserID:     actorID,
			TargetUserID:    targetID,
			PreviousIsAdmin: !state,
			NewIsAdmin:      state,
			Reason:          reason,
			ChangedAt:       time.Now().UTC(),
		},
	}

	if o.malformed {
		result.Audit.ActorUserID = 999
	}

	return result, nil
}

func (o *d2c3Operator) ChangeAccessSnapshot(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (models.AdminUserAccessResult, error) {
	o.accessCalls++

	return models.AdminUserAccessResult{
		User: models.LocalAuthUser{
			ID:        targetID,
			IsBlocked: state,
		},
		Audit: models.UserAccessAudit{
			ID:                302,
			ActorUserID:       actorID,
			TargetUserID:      targetID,
			PreviousIsBlocked: !state,
			NewIsBlocked:      state,
			Reason:            reason,
			ChangedAt:         time.Now().UTC(),
		},
	}, nil
}

type d2c3LegacyOnly struct {
	calls int
}

func (o *d2c3LegacyOnly) ChangeRole(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (int64, error) {
	o.calls++
	return 301, nil
}

func (o *d2c3LegacyOnly) ChangeAccess(
	ctx context.Context,
	actorID, targetID int,
	state bool,
	reason string,
) (int64, error) {
	o.calls++
	return 302, nil
}

func d2c3Service(
	t *testing.T,
	dir Directory,
	op Operator,
) *Service {
	t.Helper()

	service, err := New(
		d2c3Tenant,
		d2c3Verifier{},
		dir,
		op,
	)
	if err != nil {
		t.Fatal(err)
	}

	return service
}

func TestSEC006AtomicServiceUsesSnapshots(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &d2c3Operator{}
	service := d2c3Service(
		t, d2c3Directory{}, operator,
	)

	role, err := service.ChangeRoleSnapshot(
		context.Background(),
		"token-B",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Promocion autorizada",
		},
	)
	if err != nil || role.Audit.ID != 301 {
		t.Fatalf("rol atomico: %v", err)
	}

	access, err := service.ChangeAccessSnapshot(
		context.Background(),
		"token-B",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Bloqueo autorizado",
		},
	)
	if err != nil || access.Audit.ID != 302 {
		t.Fatalf("acceso atomico: %v", err)
	}

	if operator.roleCalls != 1 ||
		operator.accessCalls != 1 ||
		operator.legacyCalls != 0 {
		t.Fatal("se utilizo un operador no atomico")
	}
}

func TestSEC006AtomicServiceRejectsLegacyFallback(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	legacy := &d2c3LegacyOnly{}
	service := d2c3Service(
		t, d2c3Directory{}, legacy,
	)

	_, err := service.ChangeRoleSnapshot(
		context.Background(),
		"token-B",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Promocion autorizada",
		},
	)

	if !errors.Is(err, ErrUnavailable) ||
		legacy.calls != 0 {
		t.Fatalf(
			"fallback inseguro al operador antiguo: %v",
			err,
		)
	}
}

func TestSEC006AtomicServiceRejectsInvalidSnapshot(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &d2c3Operator{malformed: true}
	service := d2c3Service(
		t, d2c3Directory{}, operator,
	)

	_, err := service.ChangeRoleSnapshot(
		context.Background(),
		"token-B",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Promocion autorizada",
		},
	)

	if !errors.Is(err, ErrUnavailable) ||
		operator.legacyCalls != 0 {
		t.Fatalf("snapshot invalido aceptado: %v", err)
	}
}

func TestSEC006AtomicServiceRejectsBlockedActor(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &d2c3Operator{}
	service := d2c3Service(
		t,
		d2c3Directory{blocked: true},
		operator,
	)

	_, err := service.ChangeRoleSnapshot(
		context.Background(),
		"token-B",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Promocion autorizada",
		},
	)

	if !errors.Is(err, ErrForbidden) ||
		operator.roleCalls != 0 ||
		operator.legacyCalls != 0 {
		t.Fatalf("administrador bloqueado aceptado: %v", err)
	}
}

func TestSEC006AtomicServiceRejectsInvalidJWT(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &d2c3Operator{}
	service := d2c3Service(
		t, d2c3Directory{}, operator,
	)

	_, err := service.ChangeRoleSnapshot(
		context.Background(),
		"token-invalido",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Promocion autorizada",
		},
	)

	if !errors.Is(err, ErrUnauthenticated) ||
		operator.roleCalls != 0 {
		t.Fatalf("token invalido aceptado: %v", err)
	}
}

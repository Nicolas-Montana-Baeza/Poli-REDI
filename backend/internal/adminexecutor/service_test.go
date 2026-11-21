package adminexecutor

import (
	"context"
	"errors"
	"testing"
)

const (
	testTenant = "a1234567-1234-1234-1234-123456789abc"
	testOID    = "b1234567-1234-1234-1234-123456789abc"
	otherOID   = "c1234567-1234-1234-1234-123456789abc"
)

type fakeVerifier struct {
	identity Identity
	err      error
}

func (f fakeVerifier) Verify(
	ctx context.Context,
	token string,
) (Identity, error) {
	return f.identity, f.err
}

type fakeDirectory struct {
	user User
	err  error
}

func (f fakeDirectory) FindByIdentity(
	ctx context.Context,
	tenantID, oid string,
) (User, error) {
	return f.user, f.err
}

type fakeOperator struct {
	roleCalls   int
	accessCalls int
	lastActor   int
	err         error
}

func (f *fakeOperator) ChangeRole(
	ctx context.Context,
	actorID, targetID int,
	grant bool,
	reason string,
) (int64, error) {
	f.roleCalls++
	f.lastActor = actorID
	return 17, f.err
}

func (f *fakeOperator) ChangeAccess(
	ctx context.Context,
	actorID, targetID int,
	blocked bool,
	reason string,
) (int64, error) {
	f.accessCalls++
	f.lastActor = actorID
	return 18, f.err
}

func validUser() User {
	return User{
		ID:        7,
		TenantID:  testTenant,
		OID:       testOID,
		IsAdmin:   true,
		IsBlocked: false,
	}
}

func TestAdminExecutorDeniesInvalidIdentity(t *testing.T) {
	cases := []struct {
		name      string
		token     string
		identity  Identity
		user      User
		verifyErr error
		target    int
		reason    string
		expected  error
	}{
		{
			name:     "sin_token",
			user:     validUser(),
			target:   9,
			reason:   "Motivo valido",
			expected: ErrUnauthenticated,
		},
		{
			name:      "firma_invalida",
			token:     "token-invalido",
			verifyErr: errors.New("JWT rechazado"),
			user:      validUser(),
			target:    9,
			reason:    "Motivo valido",
			expected:  ErrUnauthenticated,
		},
		{
			name:  "tenant_distinto",
			token: "token",
			identity: Identity{
				TenantID: otherOID, OID: testOID,
			},
			user:     validUser(),
			target:   9,
			reason:   "Motivo valido",
			expected: ErrForbidden,
		},
		{
			name:  "oid_distinto",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: otherOID,
			},
			user:     validUser(),
			target:   9,
			reason:   "Motivo valido",
			expected: ErrForbidden,
		},
		{
			name:  "sin_admin",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
			user: func() User {
				u := validUser()
				u.IsAdmin = false
				return u
			}(),
			target:   9,
			reason:   "Motivo valido",
			expected: ErrForbidden,
		},
		{
			name:  "admin_bloqueado",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
			user: func() User {
				u := validUser()
				u.IsBlocked = true
				return u
			}(),
			target:   9,
			reason:   "Motivo valido",
			expected: ErrForbidden,
		},
		{
			name:  "autogestion",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
			user:     validUser(),
			target:   7,
			reason:   "Motivo valido",
			expected: ErrForbidden,
		},
		{
			name:  "destino_invalido",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
			user:     validUser(),
			target:   0,
			reason:   "Motivo valido",
			expected: ErrInvalidRequest,
		},
		{
			name:  "motivo_invalido",
			token: "token",
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
			user:     validUser(),
			target:   9,
			reason:   "abc",
			expected: ErrInvalidRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DEV_AUTH_ENABLED", "false")

			operator := &fakeOperator{}

			service, err := New(
				testTenant,
				fakeVerifier{
					identity: tc.identity,
					err:      tc.verifyErr,
				},
				fakeDirectory{user: tc.user},
				operator,
			)
			if err != nil {
				t.Fatal(err)
			}

			_, err = service.ChangeRole(
				context.Background(),
				tc.token,
				Request{
					TargetID: tc.target,
					State:    true,
					Reason:   tc.reason,
				},
			)

			if !errors.Is(err, tc.expected) {
				t.Fatalf(
					"esperado %v, obtenido %v",
					tc.expected, err,
				)
			}

			if operator.roleCalls != 0 {
				t.Fatal("operador ejecutado sin autorizacion")
			}
		})
	}
}

func TestAdminExecutorValidActorFromIdentity(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	operator := &fakeOperator{}

	service, err := New(
		testTenant,
		fakeVerifier{
			identity: Identity{
				TenantID: testTenant,
				OID:      testOID,
			},
		},
		fakeDirectory{user: validUser()},
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	id, err := service.ChangeRole(
		context.Background(),
		"token-verificado-por-adaptador",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "  Cambio autorizado  ",
		},
	)
	if err != nil || id != 17 ||
		operator.roleCalls != 1 ||
		operator.lastActor != 7 {
		t.Fatalf(
			"actor no derivado de identidad: id=%d err=%v",
			id, err,
		)
	}

	id, err = service.ChangeAccess(
		context.Background(),
		"token-verificado-por-adaptador",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Bloqueo autorizado",
		},
	)
	if err != nil || id != 18 ||
		operator.accessCalls != 1 ||
		operator.lastActor != 7 {
		t.Fatalf(
			"bloqueo no autorizado: id=%d err=%v",
			id, err,
		)
	}
}

func TestAdminExecutorRejectsDevelopmentAuth(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "true")

	operator := &fakeOperator{}
	service, err := New(
		testTenant,
		fakeVerifier{
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
		},
		fakeDirectory{user: validUser()},
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ChangeRole(
		context.Background(),
		"cualquier-token",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Cambio administrativo",
		},
	)

	if !errors.Is(err, ErrForbidden) ||
		operator.roleCalls != 0 {
		t.Fatalf("DEV_AUTH permitio operacion: %v", err)
	}
}

func TestAdminExecutorFailsClosed(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	_, err := New(testTenant, nil, nil, nil)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sin dependencias: %v", err)
	}

	operator := &fakeOperator{
		err: errors.New("detalle SQL interno"),
	}

	service, err := New(
		testTenant,
		fakeVerifier{
			identity: Identity{
				TenantID: testTenant, OID: testOID,
			},
		},
		fakeDirectory{user: validUser()},
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ChangeRole(
		context.Background(),
		"token",
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Cambio autorizado",
		},
	)

	if !errors.Is(err, ErrUnavailable) ||
		err.Error() == "detalle SQL interno" {
		t.Fatalf("fallo inseguro: %v", err)
	}
}

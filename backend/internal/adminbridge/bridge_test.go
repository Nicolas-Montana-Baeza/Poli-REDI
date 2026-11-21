package adminbridge

import (
	"context"
	"errors"
	"strings"
	"testing"

	"poli-redi-api/internal/models"
)

type fakeExchanger struct {
	calls    int
	received string
	result   string
	err      error
}

func (f *fakeExchanger) Exchange(
	ctx context.Context,
	token string,
) (string, error) {
	f.calls++
	f.received = token
	return f.result, f.err
}

type fakeClient struct {
	roleCalls   int
	accessCalls int
	lastToken   string
	lastTarget  int
	lastReason  string
	err         error
}

func (f *fakeClient) ChangeRole(
	ctx context.Context,
	token string,
	targetID int,
	req models.AdminUserRoleRequest,
) (models.AdminUserRoleResult, error) {
	f.roleCalls++
	f.lastToken = token
	f.lastTarget = targetID
	f.lastReason = req.Reason

	if f.err != nil {
		return models.AdminUserRoleResult{}, f.err
	}

	return models.AdminUserRoleResult{
		User: models.LocalAuthUser{
			ID:      targetID,
			IsAdmin: *req.IsAdmin,
		},
		Audit: models.UserRoleAudit{
			ID:           100,
			TargetUserID: targetID,
			ActorUserID:  7,
			NewIsAdmin:   *req.IsAdmin,
		},
	}, nil
}

func (f *fakeClient) ChangeAccess(
	ctx context.Context,
	token string,
	targetID int,
	req models.AdminUserAccessRequest,
) (models.AdminUserAccessResult, error) {
	f.accessCalls++
	f.lastToken = token
	f.lastTarget = targetID
	f.lastReason = req.Reason

	if f.err != nil {
		return models.AdminUserAccessResult{}, f.err
	}

	return models.AdminUserAccessResult{
		User: models.LocalAuthUser{
			ID:        targetID,
			IsBlocked: *req.IsBlocked,
		},
		Audit: models.UserAccessAudit{
			ID:           101,
			TargetUserID: targetID,
			ActorUserID:  7,
			NewIsBlocked: *req.IsBlocked,
		},
	}, nil
}

func TestBridgeUsesDifferentTokens(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	exchanger := &fakeExchanger{
		result: "token-exclusivo-ejecutor",
	}
	client := &fakeClient{}

	bridge, err := New(exchanger, client)
	if err != nil {
		t.Fatal(err)
	}

	state := true

	role, err := bridge.ChangeRole(
		context.Background(),
		"token-publico",
		9,
		models.AdminUserRoleRequest{
			IsAdmin: &state,
			Reason:  "  Cambio autorizado  ",
		},
	)
	if err != nil || role.Audit.ID != 100 {
		t.Fatalf("cambio de rol: %v", err)
	}

	if exchanger.received != "token-publico" ||
		client.lastToken != "token-exclusivo-ejecutor" ||
		client.lastTarget != 9 ||
		client.lastReason != "Cambio autorizado" {
		t.Fatal("frontera entre tokens o datos incorrecta")
	}

	access, err := bridge.ChangeAccess(
		context.Background(),
		"token-publico",
		9,
		models.AdminUserAccessRequest{
			IsBlocked: &state,
			Reason:    "Bloqueo autorizado",
		},
	)
	if err != nil || access.Audit.ID != 101 ||
		client.accessCalls != 1 {
		t.Fatalf("cambio de acceso: %v", err)
	}
}

func TestBridgeFailsClosed(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	state := true

	cases := []struct {
		name            string
		publicToken     string
		downstreamToken string
		target          int
		reason          string
		state           *bool
		exchangeError   error
		expected        error
	}{
		{
			name:     "sin_token",
			target:   9,
			reason:   "Cambio autorizado",
			state:    &state,
			expected: ErrUnauthenticated,
		},
		{
			name:        "sin_estado",
			publicToken: "token-A",
			target:      9,
			reason:      "Cambio autorizado",
			expected:    ErrInvalidRequest,
		},
		{
			name:        "destino_invalido",
			publicToken: "token-A",
			target:      -1,
			reason:      "Cambio autorizado",
			state:       &state,
			expected:    ErrInvalidRequest,
		},
		{
			name:        "motivo_invalido",
			publicToken: "token-A",
			target:      9,
			reason:      "abc",
			state:       &state,
			expected:    ErrInvalidRequest,
		},
		{
			name:          "OBO_no_disponible",
			publicToken:   "token-A",
			target:        9,
			reason:        "Cambio autorizado",
			state:         &state,
			exchangeError: errors.New("detalle privado"),
			expected:      ErrUnavailable,
		},
		{
			name:        "OBO_sin_token",
			publicToken: "token-A",
			target:      9,
			reason:      "Cambio autorizado",
			state:       &state,
			expected:    ErrUnavailable,
		},
		{
			name:            "token_original_reutilizado",
			publicToken:     "token-A",
			downstreamToken: "token-A",
			target:          9,
			reason:          "Cambio autorizado",
			state:           &state,
			expected:        ErrUnavailable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exchanger := &fakeExchanger{
				result: tc.downstreamToken,
				err:    tc.exchangeError,
			}
			client := &fakeClient{}
			bridge, err := New(exchanger, client)
			if err != nil {
				t.Fatal(err)
			}

			_, err = bridge.ChangeRole(
				context.Background(),
				tc.publicToken,
				tc.target,
				models.AdminUserRoleRequest{
					IsAdmin: tc.state,
					Reason:  tc.reason,
				},
			)

			if !errors.Is(err, tc.expected) {
				t.Fatalf(
					"esperado %v; recibido %v",
					tc.expected, err,
				)
			}
			if client.roleCalls != 0 {
				t.Fatal("operacion ejecutada tras rechazo")
			}
		})
	}
}

func TestBridgeRejectsDevelopmentMode(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "true")

	exchanger := &fakeExchanger{
		result: "token-B",
	}
	client := &fakeClient{}
	bridge, err := New(exchanger, client)
	if err != nil {
		t.Fatal(err)
	}

	state := true
	_, err = bridge.ChangeRole(
		context.Background(), "token-A", 9,
		models.AdminUserRoleRequest{
			IsAdmin: &state,
			Reason:  "Cambio autorizado",
		},
	)

	if !errors.Is(err, ErrForbidden) ||
		exchanger.calls != 0 ||
		client.roleCalls != 0 {
		t.Fatalf("DEV_AUTH habilito bridge: %v", err)
	}
}

func TestBridgeRejectsOversizedToken(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	exchanger := &fakeExchanger{result: "token-B"}
	client := &fakeClient{}
	bridge, err := New(exchanger, client)
	if err != nil {
		t.Fatal(err)
	}

	state := true
	_, err = bridge.ChangeRole(
		context.Background(),
		strings.Repeat("a", maxTokenLength+1),
		9,
		models.AdminUserRoleRequest{
			IsAdmin: &state,
			Reason:  "Cambio autorizado",
		},
	)

	if !errors.Is(err, ErrUnauthenticated) ||
		exchanger.calls != 0 {
		t.Fatalf("token demasiado grande aceptado: %v", err)
	}
}

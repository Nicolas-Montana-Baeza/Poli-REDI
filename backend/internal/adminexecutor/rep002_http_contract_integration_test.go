package adminexecutor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

const (
	rep002TestTenant = "11111111-1111-4111-8111-111111111111"
	rep002TestOID    = "22222222-2222-4222-8222-222222222222"
	rep002TestToken  = "delegated.token.valid"
)

type rep002ContractVerifier struct{}

func (*rep002ContractVerifier) Verify(
	_ context.Context,
	token string,
) (Identity, error) {
	if token != rep002TestToken {
		return Identity{}, errors.New("invalid token")
	}

	return Identity{
		TenantID: rep002TestTenant,
		OID:      rep002TestOID,
	}, nil
}

type rep002ContractDirectory struct {
	actor User
}

func (d *rep002ContractDirectory) FindByIdentity(
	_ context.Context,
	tenant, oid string,
) (User, error) {
	if tenant != rep002TestTenant ||
		oid != rep002TestOID {
		return User{}, ErrUnavailable
	}

	return d.actor, nil
}

type rep002ContractOperator struct {
	created []models.AdminInfraction
	calls   int
	actorID int
}

func (*rep002ContractOperator) ChangeRole(
	context.Context, int, int, bool, string,
) (int64, error) {
	return 0, ErrUnavailable
}

func (*rep002ContractOperator) ChangeAccess(
	context.Context, int, int, bool, string,
) (int64, error) {
	return 0, ErrUnavailable
}

func (o *rep002ContractOperator) CreateInfraction(
	_ context.Context,
	actorID, targetID int,
	req models.AdminCreateInfractionRequest,
) (models.AdminInfraction, error) {
	o.calls++
	o.actorID = actorID

	result := models.AdminInfraction{
		ID:            o.calls,
		TargetUserID:  targetID,
		ActorUserID:   actorID,
		ReservationID: req.ReservationID,
		Reason:        req.Reason,
		CreatedAt:     time.Now().UTC(),
	}

	o.created = append(o.created, result)
	return result, nil
}

func (o *rep002ContractOperator) ListInfractions(
	_ context.Context,
	actorID, targetID int,
) ([]models.AdminInfraction, error) {
	o.actorID = actorID

	var result []models.AdminInfraction

	for _, item := range o.created {
		if item.TargetUserID == targetID {
			result = append(result, item)
		}
	}

	return result, nil
}

func TestREP002PrivateHTTPContract(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	directory := &rep002ContractDirectory{
		actor: User{
			ID:        101,
			TenantID:  rep002TestTenant,
			OID:       rep002TestOID,
			IsAdmin:   true,
			IsBlocked: false,
		},
	}

	operator := &rep002ContractOperator{}

	service, err := New(
		rep002TestTenant,
		&rep002ContractVerifier{},
		directory,
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Mismo dispatcher HTTP privado real.
	// Operador/verificador simulados: no prueba JWT
	// criptografico ni conexion PostgreSQL.
	handler := &privateHTTPHandler{service: service}

	path := "/internal/sec006/admin/users/202/infractions"

	send := func(
		method, token, body string,
	) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequest(
			method, path, strings.NewReader(body),
		)

		if token != "" {
			req.Header.Set(
				"Authorization", "Bearer "+token,
			)
		}

		if method == http.MethodPost {
			req.Header.Set(
				"Content-Type", "application/json",
			)
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec
	}

	reason := "Incumplimiento institucional documentado"

	created := send(
		http.MethodPost,
		rep002TestToken,
		`{"reason":"`+reason+`"}`,
	)

	if created.Code != http.StatusCreated {
		t.Fatalf(
			"POST: got %d: %s",
			created.Code, created.Body.String(),
		)
	}

	if operator.calls != 1 || operator.actorID != 101 {
		t.Fatal("FAIL: identidad administrativa incorrecta")
	}

	var result models.AdminInfraction

	if err := json.Unmarshal(
		created.Body.Bytes(), &result,
	); err != nil {
		t.Fatal(err)
	}

	if result.ActorUserID != 101 ||
		result.TargetUserID != 202 ||
		result.Reason != reason {
		t.Fatal("FAIL: respuesta de creacion incorrecta")
	}

	t.Log("PASS: POST deriva actor desde identidad")

	listed := send(
		http.MethodGet,
		rep002TestToken,
		"",
	)

	if listed.Code != http.StatusOK {
		t.Fatalf("GET: got %d", listed.Code)
	}

	var history []models.AdminInfraction

	if err := json.Unmarshal(
		listed.Body.Bytes(), &history,
	); err != nil {
		t.Fatal(err)
	}

	if len(history) != 1 || history[0].ID != result.ID {
		t.Fatal("FAIL: historial incorrecto")
	}

	t.Log("PASS: GET devuelve historial autorizado")

	unauthenticated := send(
		http.MethodPost, "", `{"reason":"`+reason+`"}`,
	)

	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatal("FAIL: solicitud sin token aceptada")
	}

	invalid := send(
		http.MethodPost,
		"invalid.token.value",
		`{"reason":"`+reason+`"}`,
	)

	if invalid.Code != http.StatusUnauthorized {
		t.Fatal("FAIL: identidad invalida aceptada")
	}

	t.Log("PASS: ausencia de identidad rechazada")

	injectedActor := send(
		http.MethodPost,
		rep002TestToken,
		`{"reason":"`+reason+`","actor_user_id":999}`,
	)

	if injectedActor.Code != http.StatusBadRequest {
		t.Fatal("FAIL: actor_user_id externo aceptado")
	}

	t.Log("PASS: actor_user_id externo rechazado")

	directory.actor.IsAdmin = false

	denied := send(
		http.MethodPost,
		rep002TestToken,
		`{"reason":"`+reason+`"}`,
	)

	if denied.Code != http.StatusForbidden {
		t.Fatal("FAIL: usuario no administrador aceptado")
	}

	directory.actor.IsAdmin = true
	directory.actor.IsBlocked = true

	blocked := send(
		http.MethodGet,
		rep002TestToken,
		"",
	)

	if blocked.Code != http.StatusForbidden {
		t.Fatal("FAIL: administrador bloqueado aceptado")
	}

	if operator.calls != 1 {
		t.Fatal("FAIL: hubo escrituras no autorizadas")
	}

	t.Log("PASS: no administrador y bloqueado rechazados")
	t.Log("REP002: CONTRATO HTTP PRIVADO PASS")
}

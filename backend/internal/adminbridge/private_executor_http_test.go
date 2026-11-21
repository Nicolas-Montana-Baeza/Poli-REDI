package adminbridge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

const privateTestURL = "https://executor.internal"

type privateTransportFunc func(
	*http.Request,
) (*http.Response, error)

func (f privateTransportFunc) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

func privateResponse(
	status int,
	contentType string,
	body string,
) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header: http.Header{
			"Content-Type": {contentType},
		},
		Body: io.NopCloser(strings.NewReader(body)),
	}
}

func TestPrivateExecutorHTTPContract(t *testing.T) {
	calls := 0
	state := true
	reason := "Cambio administrativo autorizado"

	transport := privateTransportFunc(
		func(req *http.Request) (*http.Response, error) {
			calls++

			if req.Method != http.MethodPatch ||
				req.URL.Scheme != "https" ||
				req.URL.Host != "executor.internal" ||
				req.URL.Path !=
					"/internal/sec006/admin/users/9/role" ||
				req.Header.Get("Authorization") !=
					"Bearer header.payload.signature" {
				t.Fatal("solicitud HTTP privada incorrecta")
			}

			if req.Header.Get("Content-Type") !=
				"application/json" {
				t.Fatal("Content-Type incorrecto")
			}

			var request models.AdminUserRoleRequest
			if err := json.NewDecoder(
				req.Body,
			).Decode(&request); err != nil {
				t.Fatal(err)
			}

			if request.IsAdmin == nil ||
				!*request.IsAdmin ||
				request.Reason != reason {
				t.Fatal("payload administrativo incorrecto")
			}

			result := models.AdminUserRoleResult{
				User: models.LocalAuthUser{
					ID:      9,
					IsAdmin: true,
				},
				Audit: models.UserRoleAudit{
					ID:              100,
					TargetUserID:    9,
					ActorUserID:     7,
					PreviousIsAdmin: false,
					NewIsAdmin:      true,
					Reason:          reason,
					ChangedAt:       time.Now().UTC(),
				},
			}

			body, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}

			return privateResponse(
				http.StatusOK,
				"application/json",
				string(body),
			), nil
		},
	)

	client, err := NewPrivateExecutorHTTPClient(
		privateTestURL, transport,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := client.ChangeRole(
		context.Background(),
		"header.payload.signature",
		9,
		models.AdminUserRoleRequest{
			IsAdmin: &state,
			Reason:  reason,
		},
	)

	if err != nil ||
		result.Audit.ID != 100 ||
		result.User.ID != 9 ||
		calls != 1 {
		t.Fatalf(
			"contrato HTTP incorrecto: %+v %v",
			result, err,
		)
	}
}

func TestPrivateExecutorHTTPFailsClosed(t *testing.T) {
	state := true

	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{
			name:        "servicio_indisponible",
			status:      503,
			contentType: "application/json",
			body:        `{"error":"detalle interno"}`,
		},
		{
			name:        "redireccionamiento",
			status:      302,
			contentType: "text/plain",
			body:        "redirect",
		},
		{
			name:        "respuesta_HTML",
			status:      200,
			contentType: "text/html",
			body:        "<html>error</html>",
		},
		{
			name:        "JSON_invalido",
			status:      200,
			contentType: "application/json",
			body:        "{",
		},
		{
			name:        "respuesta_vacia",
			status:      200,
			contentType: "application/json",
			body:        `{}`,
		},
		{
			name:        "respuesta_excesiva",
			status:      200,
			contentType: "application/json",
			body:        strings.Repeat("x", maxPrivateResponseBytes+1),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, err := NewPrivateExecutorHTTPClient(
				privateTestURL,
				privateTransportFunc(func(
					req *http.Request,
				) (*http.Response, error) {
					return privateResponse(
						tc.status,
						tc.contentType,
						tc.body,
					), nil
				}),
			)
			if err != nil {
				t.Fatal(err)
			}

			_, err = client.ChangeRole(
				context.Background(),
				"header.payload.signature",
				9,
				models.AdminUserRoleRequest{
					IsAdmin: &state,
					Reason:  "Cambio autorizado",
				},
			)

			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf(
					"respuesta insegura aceptada: %v",
					err,
				)
			}
		})
	}
}

func TestPrivateExecutorHTTPRejectsUnsafeInputs(t *testing.T) {
	for _, endpoint := range []string{
		"http://executor.internal",
		"https://user:secret@executor.internal",
		"https://executor.internal/admin",
		"https://executor.internal/?redirect=true",
		"https://executor.internal/#fragment",
	} {
		_, err := NewPrivateExecutorHTTPClient(
			endpoint, nil,
		)
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"endpoint inseguro aceptado: %s",
				endpoint,
			)
		}
	}

	calls := 0
	client, err := NewPrivateExecutorHTTPClient(
		privateTestURL,
		privateTransportFunc(func(
			req *http.Request,
		) (*http.Response, error) {
			calls++
			return nil, errors.New("no debe ejecutarse")
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	state := true

	_, err = client.ChangeAccess(
		context.Background(),
		"token-invalido",
		9,
		models.AdminUserAccessRequest{
			IsBlocked: &state,
			Reason:    "Bloqueo autorizado",
		},
	)

	if !errors.Is(err, ErrUnavailable) ||
		calls != 0 {
		t.Fatal("token invalido llego al transporte")
	}
}

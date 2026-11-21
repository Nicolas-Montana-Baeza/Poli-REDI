package adminbridge

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const (
	oboTestTenant   = "a1234567-1234-1234-1234-123456789abc"
	oboTestPublic   = "f1234567-1234-4234-8234-123456789abc"
	oboTestExecutor = "d1234567-1234-4234-8234-123456789abc"
	oboTestSecret   = "only-a-local-test-secret"
	oboTokenA       = "headerA.payloadA.signatureA"
	oboTokenB       = "headerB.payloadB.signatureB"
)

type oboTransportFunc func(
	*http.Request,
) (*http.Response, error)

func (f oboTransportFunc) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

func oboResponse(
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

func newOBOForTest(
	t *testing.T,
	transport http.RoundTripper,
) *EntraOBOExchanger {
	t.Helper()

	exchanger, err := NewEntraOBOExchanger(
		oboTestTenant,
		oboTestPublic,
		oboTestExecutor,
		oboTestSecret,
		transport,
	)
	if err != nil {
		t.Fatal(err)
	}
	return exchanger
}

func TestEntraOBORequestContract(t *testing.T) {
	calls := 0

	transport := oboTransportFunc(
		func(req *http.Request) (*http.Response, error) {
			calls++

			if req.Method != http.MethodPost ||
				req.URL.Scheme != "https" ||
				req.URL.Host != "login.microsoftonline.com" ||
				req.URL.Path != "/"+oboTestTenant+
					"/oauth2/v2.0/token" {
				t.Fatalf(
					"endpoint OBO inesperado: %s",
					req.URL.String(),
				)
			}

			if req.Header.Get("Content-Type") !=
				"application/x-www-form-urlencoded" {
				t.Fatal("Content-Type incorrecto")
			}

			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatal(err)
			}

			values, err := url.ParseQuery(string(body))
			if err != nil {
				t.Fatal(err)
			}

			expected := map[string]string{
				"client_id":           oboTestPublic,
				"client_secret":       oboTestSecret,
				"grant_type":          oboGrantType,
				"requested_token_use": "on_behalf_of",
				"assertion":           oboTokenA,
				"scope": "api://" +
					oboTestExecutor + "/" + oboScopeName,
			}

			if len(values) != len(expected) {
				t.Fatal("parametros OAuth inesperados")
			}

			for key, value := range expected {
				items := values[key]
				if len(items) != 1 ||
					items[0] != value {
					t.Fatalf(
						"parametro OBO incorrecto: %s",
						key,
					)
				}
			}

			return oboResponse(
				http.StatusOK,
				"application/json",
				`{
					"access_token":"`+oboTokenB+`",
					"token_type":"Bearer",
					"expires_in":3600
				}`,
			), nil
		},
	)

	exchanger := newOBOForTest(t, transport)

	token, err := exchanger.Exchange(
		context.Background(),
		oboTokenA,
	)

	if err != nil || token != oboTokenB ||
		calls != 1 {
		t.Fatalf(
			"intercambio OBO incorrecto: %v",
			err,
		)
	}
}

func TestEntraOBORejectsInvalidResponses(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{
			name:        "proveedor_401",
			status:      401,
			contentType: "application/json",
			body:        `{"error_description":"SECRET-PRIVATE"}`,
		},
		{
			name:        "respuesta_no_json",
			status:      200,
			contentType: "text/html",
			body:        "<html>failure</html>",
		},
		{
			name:        "json_invalido",
			status:      200,
			contentType: "application/json",
			body:        "{",
		},
		{
			name:        "sin_token",
			status:      200,
			contentType: "application/json",
			body:        `{"token_type":"Bearer","expires_in":3600}`,
		},
		{
			name:        "tipo_invalido",
			status:      200,
			contentType: "application/json",
			body: `{
				"access_token":"x.y.z",
				"token_type":"Basic",
				"expires_in":3600
			}`,
		},
		{
			name:        "expiracion_invalida",
			status:      200,
			contentType: "application/json",
			body: `{
				"access_token":"x.y.z",
				"token_type":"Bearer",
				"expires_in":0
			}`,
		},
		{
			name:        "token_original_reutilizado",
			status:      200,
			contentType: "application/json",
			body: `{
				"access_token":"` + oboTokenA + `",
				"token_type":"Bearer",
				"expires_in":3600
			}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exchanger := newOBOForTest(
				t,
				oboTransportFunc(func(
					req *http.Request,
				) (*http.Response, error) {
					return oboResponse(
						tc.status,
						tc.contentType,
						tc.body,
					), nil
				}),
			)

			_, err := exchanger.Exchange(
				context.Background(),
				oboTokenA,
			)

			if !errors.Is(err, ErrUnavailable) ||
				strings.Contains(
					err.Error(), "SECRET-PRIVATE",
				) {
				t.Fatalf(
					"error del proveedor expuesto: %v",
					err,
				)
			}
		})
	}
}

func TestEntraOBORejectsRedirect(t *testing.T) {
	calls := 0

	exchanger := newOBOForTest(
		t,
		oboTransportFunc(func(
			req *http.Request,
		) (*http.Response, error) {
			calls++
			resp := oboResponse(
				http.StatusFound,
				"text/plain",
				"redirect",
			)
			resp.Header.Set(
				"Location",
				"https://example.invalid/collect",
			)
			return resp, nil
		}),
	)

	_, err := exchanger.Exchange(
		context.Background(), oboTokenA,
	)

	if !errors.Is(err, ErrUnavailable) ||
		calls != 1 {
		t.Fatalf(
			"redireccionamiento permitido: %v",
			err,
		)
	}
}

func TestEntraOBORejectsUnsafeConfiguration(t *testing.T) {
	_, err := NewEntraOBOExchanger(
		oboTestTenant,
		oboTestPublic,
		oboTestPublic,
		oboTestSecret,
		nil,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatal("cliente y ejecutor iguales aceptados")
	}

	_, err = NewEntraOBOExchanger(
		oboTestTenant,
		oboTestPublic,
		oboTestExecutor,
		"",
		nil,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatal("configuracion sin secreto aceptada")
	}

	_, err = NewEntraOBOExchanger(
		"tenant-invalido",
		oboTestPublic,
		oboTestExecutor,
		oboTestSecret,
		nil,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatal("tenant invalido aceptado")
	}
}

func TestEntraOBORejectsInvalidAssertion(t *testing.T) {
	calls := 0
	exchanger := newOBOForTest(
		t,
		oboTransportFunc(func(
			req *http.Request,
		) (*http.Response, error) {
			calls++
			return nil, errors.New("no debe ejecutarse")
		}),
	)

	for _, token := range []string{
		"",
		"not-a-jwt",
		"bad token.with spaces.signature",
		strings.Repeat("x", maxTokenLength+1),
	} {
		_, err := exchanger.Exchange(
			context.Background(), token,
		)
		if !errors.Is(err, ErrUnavailable) {
			t.Fatal("assertion invalida aceptada")
		}
	}

	if calls != 0 {
		t.Fatal("se realizo HTTP con assertion invalida")
	}
}

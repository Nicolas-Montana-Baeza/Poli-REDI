package adminbridge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"poli-redi-api/internal/repositories"
)

const (
	oboGrantType        = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	oboScopeName        = "PoliREDI.Admin.Execute"
	maxOBOResponseBytes = 32768
)

// EntraOBOExchanger transforma un access token de la API
// publica en otro destinado al ejecutor administrativo.
//
// El token endpoint y el scope se derivan de IDs validados;
// el usuario HTTP no puede proporcionar URLs ni scopes.
type EntraOBOExchanger struct {
	endpoint     string
	clientID     string
	clientSecret string
	scope        string
	httpClient   *http.Client
}

var _ Exchanger = (*EntraOBOExchanger)(nil)

// transport se usa exclusivamente para inyectar un transporte
// simulado en las pruebas. nil utiliza HTTPS del sistema.
//
// El secreto pertenece a la API publica como cliente OAuth
// confidencial. No es una credencial PostgreSQL.
func NewEntraOBOExchanger(
	tenantID string,
	publicAPIClientID string,
	executorAPIClientID string,
	clientSecret string,
	transport http.RoundTripper,
) (*EntraOBOExchanger, error) {
	tenant, err := repositories.NormalizeEntraTenantID(
		tenantID,
	)
	if err != nil {
		return nil, ErrUnavailable
	}

	clientID, err := repositories.NormalizeEntraTenantID(
		publicAPIClientID,
	)
	if err != nil {
		return nil, ErrUnavailable
	}

	executorID, err := repositories.NormalizeEntraTenantID(
		executorAPIClientID,
	)
	if err != nil ||
		executorID == clientID ||
		strings.TrimSpace(clientSecret) == "" {
		return nil, ErrUnavailable
	}

	if transport == nil {
		transport = http.DefaultTransport
	}

	return &EntraOBOExchanger{
		endpoint: "https://login.microsoftonline.com/" +
			tenant + "/oauth2/v2.0/token",
		clientID:     clientID,
		clientSecret: clientSecret,
		scope:        "api://" + executorID + "/" + oboScopeName,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   8 * time.Second,
			// Nunca reenviar el secreto o la assertion
			// hacia una URL de redireccionamiento.
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (e *EntraOBOExchanger) Exchange(
	ctx context.Context,
	publicAPIToken string,
) (string, error) {
	if e == nil || e.httpClient == nil ||
		ctx == nil || ctx.Err() != nil ||
		len(publicAPIToken) == 0 ||
		len(publicAPIToken) > maxTokenLength ||
		strings.Count(publicAPIToken, ".") != 2 ||
		strings.ContainsAny(publicAPIToken, " \t\r\n") {
		return "", ErrUnavailable
	}

	values := url.Values{
		"client_id":           {e.clientID},
		"client_secret":       {e.clientSecret},
		"grant_type":          {oboGrantType},
		"requested_token_use": {"on_behalf_of"},
		"assertion":           {publicAPIToken},
		"scope":               {e.scope},
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		e.endpoint,
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return "", ErrUnavailable
	}

	request.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)
	request.Header.Set("Accept", "application/json")

	response, err := e.httpClient.Do(request)
	if err != nil {
		// Nunca incluir cuerpos, tokens, secretos ni
		// mensajes privados del proveedor en el error.
		return "", ErrUnavailable
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", ErrUnavailable
	}

	mediaType, _, err := mime.ParseMediaType(
		response.Header.Get("Content-Type"),
	)
	if err != nil || mediaType != "application/json" {
		return "", ErrUnavailable
	}

	body, err := io.ReadAll(io.LimitReader(
		response.Body,
		maxOBOResponseBytes+1,
	))
	if err != nil || len(body) > maxOBOResponseBytes {
		return "", ErrUnavailable
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int64  `json:"expires_in"`
	}

	if err := json.Unmarshal(
		body, &tokenResponse,
	); err != nil {
		return "", ErrUnavailable
	}

	token := tokenResponse.AccessToken

	if tokenResponse.TokenType != "Bearer" ||
		tokenResponse.ExpiresIn <= 0 ||
		token == "" ||
		token == publicAPIToken ||
		len(token) > maxTokenLength ||
		strings.Count(token, ".") != 2 ||
		strings.ContainsAny(token, " \t\r\n") {
		return "", ErrUnavailable
	}

	return token, nil
}

// Comprobacion de que el error publico no contiene
// informacion interna del proveedor.
func IsOBOUnavailable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

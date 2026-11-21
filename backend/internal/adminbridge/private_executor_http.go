package adminbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

const maxPrivateResponseBytes = 65536

// PrivateExecutorHTTPClient implementa el contrato Client
// sin compartir conexiones ni credenciales PostgreSQL.
//
// El endpoint es configuracion confiable del despliegue;
// nunca debe obtenerse de una solicitud HTTP externa.
type PrivateExecutorHTTPClient struct {
	baseURL string
	http    *http.Client
}

var _ Client = (*PrivateExecutorHTTPClient)(nil)

func NewPrivateExecutorHTTPClient(
	rawURL string,
	transport http.RoundTripper,
) (*PrivateExecutorHTTPClient, error) {
	u, err := url.Parse(rawURL)

	if err != nil ||
		u.Scheme != "https" ||
		u.Hostname() == "" ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Opaque != "" ||
		(u.Path != "" && u.Path != "/") {
		return nil, ErrUnavailable
	}

	if transport == nil {
		// No utilizar los proxies HTTP heredados del entorno
		// para enviar tokens al ejecutor privado.
		base := http.DefaultTransport.(*http.Transport).Clone()
		base.Proxy = nil
		transport = base
	}

	return &PrivateExecutorHTTPClient{
		baseURL: strings.TrimSuffix(u.String(), "/"),
		http: &http.Client{
			Timeout:   8 * time.Second,
			Transport: transport,
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func validPrivateRequest(
	targetID int,
	reason string,
) bool {
	count := utf8.RuneCountInString(reason)

	return targetID > 0 &&
		utf8.ValidString(reason) &&
		count >= 5 &&
		count <= 500 &&
		!strings.ContainsRune(reason, '\x00')
}

func (c *PrivateExecutorHTTPClient) execute(
	ctx context.Context,
	token string,
	targetID int,
	action string,
	payload any,
	output any,
) error {
	if c == nil || c.http == nil ||
		ctx == nil || ctx.Err() != nil ||
		len(token) == 0 ||
		len(token) > maxTokenLength ||
		strings.Count(token, ".") != 2 ||
		strings.ContainsAny(token, " \t\r\n") ||
		targetID <= 0 {
		return ErrUnavailable
	}

	if action != "role" && action != "access" {
		return ErrUnavailable
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return ErrUnavailable
	}

	endpoint := c.baseURL +
		"/internal/sec006/admin/users/" +
		strconv.Itoa(targetID) +
		"/" + action

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return ErrUnavailable
	}

	request.Header.Set(
		"Authorization", "Bearer "+token,
	)
	request.Header.Set(
		"Content-Type", "application/json",
	)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Cache-Control", "no-store")

	response, err := c.http.Do(request)
	if err != nil {
		return ErrUnavailable
	}
	defer response.Body.Close()

	// No redirecciones, respuestas parciales ni éxitos
	// ambiguos. Nunca se reintenta automáticamente.
	if response.StatusCode != http.StatusOK {
		return privateHTTPStatusError(response.StatusCode)
	}

	mediaType, _, err := mime.ParseMediaType(
		response.Header.Get("Content-Type"),
	)
	if err != nil || mediaType != "application/json" {
		return ErrUnavailable
	}

	data, err := io.ReadAll(io.LimitReader(
		response.Body,
		maxPrivateResponseBytes+1,
	))
	if err != nil ||
		len(data) > maxPrivateResponseBytes {
		return ErrUnavailable
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(output); err != nil {
		return ErrUnavailable
	}

	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return ErrUnavailable
	}

	return nil
}

func (c *PrivateExecutorHTTPClient) ChangeRole(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminUserRoleRequest,
) (models.AdminUserRoleResult, error) {
	empty := models.AdminUserRoleResult{}

	request.Reason = strings.TrimSpace(request.Reason)

	if request.IsAdmin == nil ||
		!validPrivateRequest(targetID, request.Reason) {
		return empty, ErrInvalidRequest
	}

	var result models.AdminUserRoleResult

	err := c.execute(
		ctx, token, targetID, "role",
		request, &result,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}
	if result.User.ID != targetID ||
		result.User.IsAdmin != *request.IsAdmin ||
		result.Audit.ID <= 0 ||
		result.Audit.ActorUserID <= 0 ||
		result.Audit.ActorUserID == targetID ||
		result.Audit.TargetUserID != targetID ||
		result.Audit.NewIsAdmin != *request.IsAdmin ||
		result.Audit.PreviousIsAdmin == *request.IsAdmin ||
		result.Audit.Reason != request.Reason ||
		result.Audit.ChangedAt.IsZero() {
		return empty, ErrUnavailable
	}

	return result, nil
}

func (c *PrivateExecutorHTTPClient) ChangeAccess(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminUserAccessRequest,
) (models.AdminUserAccessResult, error) {
	empty := models.AdminUserAccessResult{}

	request.Reason = strings.TrimSpace(request.Reason)

	if request.IsBlocked == nil ||
		!validPrivateRequest(targetID, request.Reason) {
		return empty, ErrInvalidRequest
	}

	var result models.AdminUserAccessResult

	err := c.execute(
		ctx, token, targetID, "access",
		request, &result,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}
	if result.User.ID != targetID ||
		result.User.IsBlocked != *request.IsBlocked ||
		result.Audit.ID <= 0 ||
		result.Audit.ActorUserID <= 0 ||
		result.Audit.ActorUserID == targetID ||
		result.Audit.TargetUserID != targetID ||
		result.Audit.NewIsBlocked != *request.IsBlocked ||
		result.Audit.PreviousIsBlocked == *request.IsBlocked ||
		result.Audit.Reason != request.Reason ||
		result.Audit.ChangedAt.IsZero() {
		return empty, ErrUnavailable
	}

	return result, nil
}

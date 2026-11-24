package adminexecutor

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

const maxPrivateRequestBytes = 4096

// El receptor no consulta auditorias despues del COMMIT.
// Su servicio debe contar con un operador atomico.
type privateHTTPHandler struct {
	service *Service
}

func NewPrivateAdminHTTPHandler(
	service *Service,
) (http.Handler, error) {
	if service == nil {
		return nil, ErrUnavailable
	}

	if _, err := service.atomicOperator(); err != nil {
		return nil, ErrUnavailable
	}

	return &privateHTTPHandler{service: service}, nil
}

func privateHTTPError(
	w http.ResponseWriter,
	status int,
) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	_, _ = w.Write([]byte(
		`{"error":"operacion administrativa rechazada"}`,
	))
}

func privateHTTPStatus(err error) int {
	switch {
	case errors.Is(err, ErrUnauthenticated):
		return http.StatusUnauthorized
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, ErrInvalidRequest):
		return http.StatusBadRequest
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusServiceUnavailable
	}
}

func privateBearer(r *http.Request) (string, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}

	parts := strings.SplitN(values[0], " ", 2)
	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	token := parts[1]
	if token == "" ||
		len(token) > maxJWTLength ||
		strings.ContainsAny(token, " \t\r\n") {
		return "", false
	}

	return token, true
}

func privatePath(path string) (int, string, bool) {
	const prefix = "/internal/sec006/admin/users/"

	if !strings.HasPrefix(path, prefix) {
		return 0, "", false
	}

	parts := strings.Split(
		strings.TrimPrefix(path, prefix), "/",
	)
	if len(parts) != 2 {
		return 0, "", false
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil || id <= 0 {
		return 0, "", false
	}

	if parts[1] != "role" && parts[1] != "access" {
		return 0, "", false
	}

	return id, parts[1], true
}

func decodePrivateRequest(
	w http.ResponseWriter,
	r *http.Request,
	out any,
) error {
	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)
	if err != nil || mediaType != "application/json" {
		return ErrInvalidRequest
	}

	r.Body = http.MaxBytesReader(
		w, r.Body, maxPrivateRequestBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		return ErrInvalidRequest
	}

	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return ErrInvalidRequest
	}

	return nil
}

func validPrivateReason(reason string) bool {
	n := utf8.RuneCountInString(reason)
	return utf8.ValidString(reason) &&
		n >= 5 && n <= 500 &&
		!strings.ContainsRune(reason, '\x00')
}

func (h *privateHTTPHandler) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if strings.HasSuffix(r.URL.Path, "/infractions") {
		h.serveREP002(w, r)
		return
	}

	if r.Method != http.MethodPatch {
		privateHTTPError(w, http.StatusMethodNotAllowed)
		return
	}

	if r.URL.RawQuery != "" {
		privateHTTPError(w, http.StatusBadRequest)
		return
	}

	targetID, action, ok := privatePath(r.URL.Path)
	if !ok {
		privateHTTPError(w, http.StatusNotFound)
		return
	}

	token, ok := privateBearer(r)
	if !ok {
		privateHTTPError(w, http.StatusUnauthorized)
		return
	}

	ctx := r.Context()

	if action == "role" {
		var request models.AdminUserRoleRequest

		if decodePrivateRequest(w, r, &request) != nil ||
			request.IsAdmin == nil ||
			!validPrivateReason(
				strings.TrimSpace(request.Reason),
			) {
			privateHTTPError(w, http.StatusBadRequest)
			return
		}

		request.Reason = strings.TrimSpace(request.Reason)

		result, err := h.service.ChangeRoleSnapshot(
			ctx, token,
			Request{
				TargetID: targetID,
				State:    *request.IsAdmin,
				Reason:   request.Reason,
			},
		)
		if err != nil {
			privateHTTPError(w, privateHTTPStatus(err))
			return
		}

		privateHTTPJSON(w, result)
		return
	}

	var request models.AdminUserAccessRequest

	if decodePrivateRequest(w, r, &request) != nil ||
		request.IsBlocked == nil ||
		!validPrivateReason(
			strings.TrimSpace(request.Reason),
		) {
		privateHTTPError(w, http.StatusBadRequest)
		return
	}

	request.Reason = strings.TrimSpace(request.Reason)

	result, err := h.service.ChangeAccessSnapshot(
		ctx, token,
		Request{
			TargetID: targetID,
			State:    *request.IsBlocked,
			Reason:   request.Reason,
		},
	)
	if err != nil {
		privateHTTPError(w, privateHTTPStatus(err))
		return
	}

	privateHTTPJSON(w, result)
}

func privateHTTPJSON(
	w http.ResponseWriter,
	value any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}

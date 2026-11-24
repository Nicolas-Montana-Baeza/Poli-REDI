package adminexecutor

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"poli-redi-api/internal/models"
)

func rep002PrivateTarget(path string) (int, bool) {
	const prefix = "/internal/sec006/admin/users/"

	if !strings.HasPrefix(path, prefix) {
		return 0, false
	}

	parts := strings.Split(
		strings.TrimPrefix(path, prefix), "/",
	)

	if len(parts) != 2 || parts[1] != "infractions" {
		return 0, false
	}

	id, err := strconv.Atoi(parts[0])
	return id, err == nil && id > 0
}

func (h *privateHTTPHandler) serveREP002(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if r.Method != http.MethodGet &&
		r.Method != http.MethodPost {
		privateHTTPError(w, http.StatusMethodNotAllowed)
		return
	}

	if r.URL.RawQuery != "" {
		privateHTTPError(w, http.StatusBadRequest)
		return
	}

	targetID, ok := rep002PrivateTarget(r.URL.Path)
	if !ok {
		privateHTTPError(w, http.StatusNotFound)
		return
	}

	token, ok := privateBearer(r)
	if !ok {
		privateHTTPError(w, http.StatusUnauthorized)
		return
	}

	if h.service == nil {
		privateHTTPError(w, http.StatusServiceUnavailable)
		return
	}

	if r.Method == http.MethodGet {
		if r.ContentLength > 0 ||
			len(r.TransferEncoding) > 0 {
			privateHTTPError(w, http.StatusBadRequest)
			return
		}

		result, err := h.service.ListInfractions(
			r.Context(), token, targetID,
		)
		if err != nil {
			privateHTTPError(w, privateHTTPStatus(err))
			return
		}

		privateHTTPJSON(w, result)
		return
	}

	var request models.AdminCreateInfractionRequest

	if err := decodePrivateRequest(
		w, r, &request,
	); err != nil {
		privateHTTPError(w, http.StatusBadRequest)
		return
	}

	request.Reason = strings.TrimSpace(request.Reason)

	if !validREP002Reason(request.Reason) ||
		(request.ReservationID != nil &&
			*request.ReservationID <= 0) {
		privateHTTPError(w, http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateInfraction(
		r.Context(), token, targetID, request,
	)
	if err != nil {
		privateHTTPError(w, privateHTTPStatus(err))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(result)
}

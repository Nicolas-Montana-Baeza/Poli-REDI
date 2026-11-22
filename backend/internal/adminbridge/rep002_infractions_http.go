package adminbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"poli-redi-api/internal/models"
)

// Solo utiliza la URL HTTPS y el transporte privado
// configurados por NewPrivateExecutorHTTPClient.
func (c *PrivateExecutorHTTPClient) rep002Execute(
	ctx context.Context,
	token string,
	targetID int,
	method string,
	payload any,
	output any,
) error {
	if c == nil || c.http == nil ||
		ctx == nil || ctx.Err() != nil ||
		targetID <= 0 ||
		len(token) == 0 ||
		len(token) > maxTokenLength ||
		strings.Count(token, ".") != 2 ||
		strings.ContainsAny(token, " \t\r\n") {
		return ErrUnavailable
	}

	if method != http.MethodGet &&
		method != http.MethodPost {
		return ErrUnavailable
	}

	var body io.Reader

	if method == http.MethodPost {
		data, err := json.Marshal(payload)
		if err != nil {
			return ErrUnavailable
		}
		body = bytes.NewReader(data)
	}

	endpoint := c.baseURL +
		"/internal/sec006/admin/users/" +
		strconv.Itoa(targetID) +
		"/infractions"

	request, err := http.NewRequestWithContext(
		ctx, method, endpoint, body,
	)
	if err != nil {
		return ErrUnavailable
	}

	request.Header.Set(
		"Authorization", "Bearer "+token,
	)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Cache-Control", "no-store")

	if method == http.MethodPost {
		request.Header.Set(
			"Content-Type", "application/json",
		)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return ErrUnavailable
	}
	defer response.Body.Close()

	expected := http.StatusOK
	if method == http.MethodPost {
		expected = http.StatusCreated
	}

	if response.StatusCode != expected {
		return privateHTTPStatusError(
			response.StatusCode,
		)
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

	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)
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

func (c *PrivateExecutorHTTPClient) CreateInfraction(
	ctx context.Context,
	token string,
	targetID int,
	request models.AdminCreateInfractionRequest,
) (models.AdminInfraction, error) {
	empty := models.AdminInfraction{}

	request.Reason = strings.TrimSpace(
		request.Reason,
	)

	if !validREP002Request(targetID, request) {
		return empty, ErrInvalidRequest
	}

	var result models.AdminInfraction

	err := c.rep002Execute(
		ctx,
		token,
		targetID,
		http.MethodPost,
		request,
		&result,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}

	return result, nil
}

func (c *PrivateExecutorHTTPClient) ListInfractions(
	ctx context.Context,
	token string,
	targetID int,
) ([]models.AdminInfraction, error) {
	if targetID <= 0 {
		return nil, ErrInvalidRequest
	}

	var result []models.AdminInfraction

	err := c.rep002Execute(
		ctx,
		token,
		targetID,
		http.MethodGet,
		nil,
		&result,
	)
	if err != nil {
		return nil, safeAdminBridgeError(err)
	}

	return result, nil
}

package adminbridge

import (
	"context"
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

const maxTokenLength = 16384

var (
	ErrUnavailable     = errors.New("servicio administrativo no disponible")
	ErrUnauthenticated = errors.New("token de usuario ausente")
	ErrInvalidRequest  = errors.New("solicitud administrativa invalida")
	ErrForbidden       = errors.New("operacion no autorizada")
)

// Exchanger representa OAuth On-Behalf-Of.
// Debe obtener un token nuevo, destinado al ejecutor.
type Exchanger interface {
	Exchange(
		ctx context.Context,
		publicAPIToken string,
	) (executorToken string, err error)
}

// Client representa la comunicacion privada con el ejecutor.
// Nunca recibe actorID: el ejecutor lo deriva del JWT validado.
type Client interface {
	ChangeRole(
		ctx context.Context,
		executorToken string,
		targetID int,
		request models.AdminUserRoleRequest,
	) (models.AdminUserRoleResult, error)

	ChangeAccess(
		ctx context.Context,
		executorToken string,
		targetID int,
		request models.AdminUserAccessRequest,
	) (models.AdminUserAccessResult, error)
}

type Bridge struct {
	exchanger Exchanger
	client    Client
}

func New(exchanger Exchanger, client Client) (*Bridge, error) {
	if exchanger == nil || client == nil {
		return nil, ErrUnavailable
	}

	return &Bridge{
		exchanger: exchanger,
		client:    client,
	}, nil
}

func (b *Bridge) prepare(
	ctx context.Context,
	publicToken string,
	targetID int,
	reason string,
	statePresent bool,
) (string, string, error) {
	if b == nil || b.exchanger == nil ||
		b.client == nil || ctx == nil ||
		ctx.Err() != nil {
		return "", "", ErrUnavailable
	}

	// La autenticacion de desarrollo no autoriza
	// operaciones a traves del bridge.
	if strings.EqualFold(
		strings.TrimSpace(os.Getenv("DEV_AUTH_ENABLED")),
		"true",
	) {
		return "", "", ErrForbidden
	}

	publicToken = strings.TrimSpace(publicToken)

	if publicToken == "" ||
		len(publicToken) > maxTokenLength {
		return "", "", ErrUnauthenticated
	}

	reason = strings.TrimSpace(reason)
	reasonLength := utf8.RuneCountInString(reason)

	if targetID <= 0 || !statePresent ||
		reasonLength < 5 || reasonLength > 500 ||
		strings.ContainsRune(reason, '\x00') {
		return "", "", ErrInvalidRequest
	}

	executorToken, err := b.exchanger.Exchange(
		ctx, publicToken,
	)

	if err != nil ||
		executorToken == "" ||
		executorToken == publicToken ||
		len(executorToken) > maxTokenLength ||
		strings.ContainsAny(executorToken, " \t\r\n") {
		return "", "", ErrUnavailable
	}

	return executorToken, reason, nil
}

func (b *Bridge) ChangeRole(
	ctx context.Context,
	publicToken string,
	targetID int,
	req models.AdminUserRoleRequest,
) (models.AdminUserRoleResult, error) {
	empty := models.AdminUserRoleResult{}

	token, reason, err := b.prepare(
		ctx,
		publicToken,
		targetID,
		req.Reason,
		req.IsAdmin != nil,
	)
	if err != nil {
		return empty, err
	}

	req.Reason = reason

	result, err := b.client.ChangeRole(
		ctx, token, targetID, req,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}
	if result.User.ID != targetID ||
		result.Audit.ID <= 0 ||
		result.Audit.TargetUserID != targetID ||
		result.Audit.ActorUserID <= 0 ||
		result.User.IsAdmin != *req.IsAdmin ||
		result.Audit.NewIsAdmin != *req.IsAdmin {
		return empty, ErrUnavailable
	}

	return result, nil
}

func (b *Bridge) ChangeAccess(
	ctx context.Context,
	publicToken string,
	targetID int,
	req models.AdminUserAccessRequest,
) (models.AdminUserAccessResult, error) {
	empty := models.AdminUserAccessResult{}

	token, reason, err := b.prepare(
		ctx,
		publicToken,
		targetID,
		req.Reason,
		req.IsBlocked != nil,
	)
	if err != nil {
		return empty, err
	}

	req.Reason = reason

	result, err := b.client.ChangeAccess(
		ctx, token, targetID, req,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}
	if result.User.ID != targetID ||
		result.Audit.ID <= 0 ||
		result.Audit.TargetUserID != targetID ||
		result.Audit.ActorUserID <= 0 ||
		result.User.IsBlocked != *req.IsBlocked ||
		result.Audit.NewIsBlocked != *req.IsBlocked {
		return empty, ErrUnavailable
	}

	return result, nil
}

package adminbridge

import (
	"context"
	"strings"
	"unicode/utf8"

	"poli-redi-api/internal/models"
)

// Contrato adicional. No modifica Client ni los contratos
// históricos de roles y accesos.
type rep002PrivateClient interface {
	CreateInfraction(
		context.Context, string, int,
		models.AdminCreateInfractionRequest,
	) (models.AdminInfraction, error)

	ListInfractions(
		context.Context, string, int,
	) ([]models.AdminInfraction, error)
}

func validREP002Request(
	targetID int,
	req models.AdminCreateInfractionRequest,
) bool {
	reason := strings.TrimSpace(req.Reason)
	length := utf8.RuneCountInString(reason)

	return targetID > 0 &&
		utf8.ValidString(reason) &&
		length >= 10 &&
		length <= 2000 &&
		!strings.ContainsRune(reason, '\x00') &&
		(req.ReservationID == nil ||
			*req.ReservationID > 0)
}

// Usa las mismas protecciones de token y OBO que
// ChangeRole y ChangeAccess. El marcador es interno;
// nunca se envía al ejecutor ni se registra como motivo.
func (b *Bridge) prepareREP002(
	ctx context.Context,
	publicToken string,
	targetID int,
) (rep002PrivateClient, string, error) {
	if b == nil {
		return nil, "", ErrUnavailable
	}

	client, ok := b.client.(rep002PrivateClient)
	if !ok {
		return nil, "", ErrUnavailable
	}

	token, _, err := b.prepare(
		ctx,
		publicToken,
		targetID,
		"REP002_AUTHORIZATION",
		true,
	)
	if err != nil {
		return nil, "", err
	}

	return client, token, nil
}

func (b *Bridge) CreateInfraction(
	ctx context.Context,
	publicToken string,
	targetID int,
	req models.AdminCreateInfractionRequest,
) (models.AdminInfraction, error) {
	empty := models.AdminInfraction{}

	req.Reason = strings.TrimSpace(req.Reason)

	if !validREP002Request(targetID, req) {
		return empty, ErrInvalidRequest
	}

	client, token, err := b.prepareREP002(
		ctx, publicToken, targetID,
	)
	if err != nil {
		return empty, err
	}

	result, err := client.CreateInfraction(
		ctx, token, targetID, req,
	)
	if err != nil {
		return empty, safeAdminBridgeError(err)
	}

	if result.ID <= 0 ||
		result.TargetUserID != targetID ||
		result.ActorUserID <= 0 ||
		result.Reason != req.Reason ||
		result.CreatedAt.IsZero() {
		return empty, ErrUnavailable
	}

	if (result.ReservationID == nil) !=
		(req.ReservationID == nil) {
		return empty, ErrUnavailable
	}

	if req.ReservationID != nil &&
		*result.ReservationID != *req.ReservationID {
		return empty, ErrUnavailable
	}

	return result, nil
}

func (b *Bridge) ListInfractions(
	ctx context.Context,
	publicToken string,
	targetID int,
) ([]models.AdminInfraction, error) {
	client, token, err := b.prepareREP002(
		ctx, publicToken, targetID,
	)
	if err != nil {
		return nil, err
	}

	result, err := client.ListInfractions(
		ctx, token, targetID,
	)
	if err != nil {
		return nil, safeAdminBridgeError(err)
	}

	for _, item := range result {
		if item.ID <= 0 ||
			item.TargetUserID != targetID ||
			item.ActorUserID <= 0 ||
			item.CreatedAt.IsZero() {
			return nil, ErrUnavailable
		}
	}

	if result == nil {
		return []models.AdminInfraction{}, nil
	}

	return result, nil
}

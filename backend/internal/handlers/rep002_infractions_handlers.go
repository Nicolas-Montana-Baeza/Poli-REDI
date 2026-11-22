package handlers

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/models"
)

// Contrato separado: no modifica SEC006AdminBridge.
// El ejecutor debe verificar nuevamente el token delegado.
type REP002InfractionsBridge interface {
	CreateInfraction(
		context.Context,
		string,
		int,
		models.AdminCreateInfractionRequest,
	) (models.AdminInfraction, error)

	ListInfractions(
		context.Context,
		string,
		int,
	) ([]models.AdminInfraction, error)
}

func validateREP002Create(
	request *models.AdminCreateInfractionRequest,
) bool {
	request.Reason = strings.TrimSpace(request.Reason)

	length := utf8.RuneCountInString(request.Reason)
	if length < 10 || length > 2000 {
		return false
	}

	if request.ReservationID != nil &&
		*request.ReservationID <= 0 {
		return false
	}

	return true
}

func REP002CreateInfractionViaBridge(
	bridge REP002InfractionsBridge,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if bridge == nil {
			return sec006BridgeError(
				c, adminbridge.ErrUnavailable,
			)
		}

		targetID, token, status, message :=
			sec006BridgePrelude(c)

		if status != 0 {
			return c.Status(status).JSON(
				fiber.Map{"error": message},
			)
		}

		var request models.AdminCreateInfractionRequest

		if err := decodeStrictJSON(
			c.Body(), &request,
		); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				fiber.Map{
					"error": "datos invalidos o campos no permitidos",
				},
			)
		}

		if !validateREP002Create(&request) {
			return c.Status(fiber.StatusBadRequest).JSON(
				fiber.Map{
					"error": "motivo o reserva invalidos",
				},
			)
		}

		result, err := bridge.CreateInfraction(
			c.UserContext(),
			token,
			targetID,
			request,
		)
		if err != nil {
			return sec006BridgeError(c, err)
		}

		return c.Status(fiber.StatusCreated).JSON(result)
	}
}

func REP002ListInfractionsViaBridge(
	bridge REP002InfractionsBridge,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if bridge == nil {
			return sec006BridgeError(
				c, adminbridge.ErrUnavailable,
			)
		}

		targetID, token, status, message :=
			sec006BridgePrelude(c)

		if status != 0 {
			return c.Status(status).JSON(
				fiber.Map{"error": message},
			)
		}

		result, err := bridge.ListInfractions(
			c.UserContext(),
			token,
			targetID,
		)
		if err != nil {
			return sec006BridgeError(c, err)
		}

		if result == nil {
			result = []models.AdminInfraction{}
		}

		return c.JSON(result)
	}
}

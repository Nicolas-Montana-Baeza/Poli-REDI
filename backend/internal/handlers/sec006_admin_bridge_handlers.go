package handlers

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/middleware"
	"poli-redi-api/internal/models"
)

// SEC006AdminBridge describe exclusivamente las operaciones
// permitidas desde los handlers públicos.
//
// No entrega actorID al ejecutor: la identidad se deriva
// del token delegado y se verifica nuevamente allí.
type SEC006AdminBridge interface {
	ChangeRole(
		context.Context,
		string,
		int,
		models.AdminUserRoleRequest,
	) (models.AdminUserRoleResult, error)

	ChangeAccess(
		context.Context,
		string,
		int,
		models.AdminUserAccessRequest,
	) (models.AdminUserAccessResult, error)
}

var _ SEC006AdminBridge = (*adminbridge.Bridge)(nil)

func sec006BridgeError(
	c *fiber.Ctx,
	err error,
) error {
	switch {
	case errors.Is(err, adminbridge.ErrUnauthenticated):
		return c.Status(fiber.StatusUnauthorized).JSON(
			fiber.Map{"error": "usuario no autenticado"},
		)

	case errors.Is(err, adminbridge.ErrForbidden):
		return c.Status(fiber.StatusForbidden).JSON(
			fiber.Map{"error": "operacion no autorizada"},
		)

	case errors.Is(err, adminbridge.ErrInvalidRequest):
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{"error": "solicitud administrativa invalida"},
		)

	case errors.Is(err, adminbridge.ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(
			fiber.Map{"error": "usuario no encontrado"},
		)

	case errors.Is(err, adminbridge.ErrConflict):
		return c.Status(fiber.StatusConflict).JSON(
			fiber.Map{"error": "conflicto administrativo"},
		)

	default:
		return c.Status(fiber.StatusServiceUnavailable).JSON(
			fiber.Map{"error": "servicio administrativo no disponible"},
		)
	}
}

func sec006BridgePrelude(
	c *fiber.Ctx,
) (int, string, int, string) {
	actor, ok := middleware.GetLocalUser(c)

	if !ok {
		return 0, "", fiber.StatusUnauthorized,
			"usuario no autenticado"
	}

	targetID, err := strconv.Atoi(c.Params("id"))
	if err != nil || targetID <= 0 {
		return 0, "", fiber.StatusNotFound,
			"usuario no encontrado"
	}

	if actor.ID <= 0 ||
		!actor.IsAdmin ||
		actor.IsBlocked ||
		actor.ID == targetID {
		return 0, "", fiber.StatusForbidden,
			"operacion no autorizada"
	}

	if strings.EqualFold(
		strings.TrimSpace(os.Getenv("DEV_AUTH_ENABLED")),
		"true",
	) {
		return 0, "", fiber.StatusForbidden,
			"operacion no autorizada"
	}

	authorization := c.Get("Authorization")
	parts := strings.Split(authorization, " ")

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") ||
		parts[1] == "" ||
		strings.ContainsAny(parts[1], " \t\r\n") {
		return 0, "", fiber.StatusUnauthorized,
			"token de acceso invalido"
	}

	return targetID, parts[1], 0, ""
}

// SEC006RoleViaBridge es una fábrica de handlers.
// No contiene acceso directo a PostgreSQL.
func SEC006RoleViaBridge(
	bridge SEC006AdminBridge,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if bridge == nil {
			return sec006BridgeError(
				c, adminbridge.ErrUnavailable,
			)
		}

		targetID, token, status, message := sec006BridgePrelude(c)
		if status != 0 {
			return c.Status(status).JSON(
				fiber.Map{"error": message},
			)
		}

		var request models.AdminUserRoleRequest

		if err := decodeStrictJSON(
			c.Body(), &request,
		); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				fiber.Map{
					"error": "datos invalidos o campos no permitidos",
				},
			)
		}

		result, err := bridge.ChangeRole(
			c.UserContext(),
			token,
			targetID,
			request,
		)
		if err != nil {
			return sec006BridgeError(c, err)
		}

		return c.JSON(result)
	}
}

// SEC006AccessViaBridge aplica el mismo control
// al bloqueo y desbloqueo administrativo.
func SEC006AccessViaBridge(
	bridge SEC006AdminBridge,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if bridge == nil {
			return sec006BridgeError(
				c, adminbridge.ErrUnavailable,
			)
		}

		targetID, token, status, message := sec006BridgePrelude(c)
		if status != 0 {
			return c.Status(status).JSON(
				fiber.Map{"error": message},
			)
		}

		var request models.AdminUserAccessRequest

		if err := decodeStrictJSON(
			c.Body(), &request,
		); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				fiber.Map{
					"error": "datos invalidos o campos no permitidos",
				},
			)
		}

		result, err := bridge.ChangeAccess(
			c.UserContext(),
			token,
			targetID,
			request,
		)
		if err != nil {
			return sec006BridgeError(c, err)
		}

		return c.JSON(result)
	}
}

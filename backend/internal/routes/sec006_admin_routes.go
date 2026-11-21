package routes

import (
	"github.com/gofiber/fiber/v2"

	"poli-redi-api/internal/handlers"
	"poli-redi-api/internal/middleware"
)

// Solo registra mutaciones mediante el puente aislado.
// Un bridge nil debe fallar cerrado, nunca usar SQL heredado.
func registerSEC006AdminMutationRoutes(
	protected fiber.Router,
	bridge handlers.SEC006AdminBridge,
) {
	protected.Patch(
		"/admin/users/:id/access",
		middleware.RequireAdmin(),
		handlers.SEC006AccessViaBridge(bridge),
	)

	protected.Patch(
		"/admin/users/:id/role",
		middleware.RequireAdmin(),
		handlers.SEC006RoleViaBridge(bridge),
	)
}

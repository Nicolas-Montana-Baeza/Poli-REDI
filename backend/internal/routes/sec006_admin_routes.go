package routes

import (
	"github.com/gofiber/fiber/v2"
	"os"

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

	// REP-002: cerrado por defecto hasta validar el
	// ejecutor y la cadena completa de migraciones.
	if os.Getenv("REP002_ADMIN_ROUTES_ENABLED") != "true" {
		return
	}

	// No modificar el contrato historico de SEC-006.
	rep002, ok := bridge.(handlers.REP002InfractionsBridge)
	if !ok {
		return
	}

	protected.Post(
		"/admin/users/:id/infractions",
		middleware.RequireAdmin(),
		handlers.REP002CreateInfractionViaBridge(rep002),
	)

	protected.Get(
		"/admin/users/:id/infractions",
		middleware.RequireAdmin(),
		handlers.REP002ListInfractionsViaBridge(rep002),
	)
}

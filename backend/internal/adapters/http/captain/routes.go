package captain

import (
	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// Deps son las dependencias del handler de capitan.
//
// Tokens es opcional: si se entrega, el grupo protegido exige autenticacion
// antes de validar el rol. Si no, la integracion puede aplicar
// middleware.Authenticate en el router padre.
type Deps struct {
	// CaptainService es el caso de uso de capitan.
	CaptainService *captain.Service
	// Tokens verifica el access token de los endpoints protegidos.
	Tokens ports.TokenService
}

// RegisterRoutes monta las rutas del modulo capitan.
//
// Las rutas publicas (canje y login) no exigen autenticacion. Las de
// gestion de plantilla exigen rol CAPTAIN o ADMIN.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Post("/invitations/redeem", h.RedeemInvitation)
	r.Post("/auth/captain/login", h.Login)

	r.Group(func(cr chi.Router) {
		if h.tokens != nil {
			cr.Use(middleware.Authenticate(h.tokens))
		}
		cr.Use(middleware.RequireRole(contract.RoleCaptain, contract.RoleAdmin))

		cr.Get("/captain/team", h.GetTeam)
		cr.Post("/captain/players", h.CreatePlayer)
		cr.Patch("/captain/players/{playerId}", h.UpdatePlayer)
		cr.Delete("/captain/players/{playerId}", h.DeletePlayer)
	})
}

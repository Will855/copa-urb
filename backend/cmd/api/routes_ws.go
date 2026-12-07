package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// mountWebSockets monta las dos salas de WebSocket, fuera de /api/v1.
//
//	GET /ws/tournaments/{slug}/public  — solo lectura, sin autenticacion
//	GET /ws/matches/{matchId}/mesa     — requiere JWT REFEREE o ADMIN
//
// En la sala de mesa el token viaja en el query param `?token=`: los
// navegadores no permiten cabeceras personalizadas en el handshake.
func mountWebSockets(r chi.Router, deps *Deps) {
	r.Get("/ws/tournaments/{slug}/public", func(w http.ResponseWriter, req *http.Request) {
		deps.Hub.ServePublic(w, req, chi.URLParam(req, "slug"))
	})

	r.Get("/ws/matches/{matchId}/mesa", func(w http.ResponseWriter, req *http.Request) {
		principal, ok := mesaPrincipal(w, req, deps)
		if !ok {
			return
		}
		deps.Hub.ServeMatch(w, req, chi.URLParam(req, "matchId"), principal)
	})
}

// mesaPrincipal valida el token de la sala de mesa y su rol.
func mesaPrincipal(w http.ResponseWriter, req *http.Request, deps *Deps) (contract.Principal, bool) {
	token := req.URL.Query().Get("token")
	if token == "" {
		respond.Error(w, req, contract.Unauthorized("falta el token de autenticacion"))
		return contract.Principal{}, false
	}

	principal, err := deps.Tokens.VerifyAccessToken(req.Context(), token)
	if err != nil {
		respond.Error(w, req, contract.Unauthorized("token de autenticacion invalido o expirado"))
		return contract.Principal{}, false
	}

	if principal.Role != contract.RoleReferee && principal.Role != contract.RoleAdmin {
		respond.Error(w, req, contract.Forbidden("la sala de mesa requiere rol REFEREE o ADMIN"))
		return contract.Principal{}, false
	}

	return principal, true
}

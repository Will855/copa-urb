// Package captain expone los endpoints HTTP del flujo de capitan:
// canje de invitacion, login y gestion de la plantilla.
package captain

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// Handler adapta HTTP al caso de uso de capitan. No contiene logica de
// negocio: solo traduce HTTP <-> caso de uso.
type Handler struct {
	service *captain.Service
	tokens  ports.TokenService
}

// NewHandler construye el handler con sus dependencias.
func NewHandler(deps Deps) *Handler {
	return &Handler{service: deps.CaptainService, tokens: deps.Tokens}
}

// RedeemInvitation canjea un token de invitacion y crea el equipo.
//
// POST /api/v1/invitations/redeem (publico)
func (h *Handler) RedeemInvitation(w http.ResponseWriter, r *http.Request) {
	var req RedeemInvitationRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	out, err := h.service.RedeemInvitation(r.Context(), captain.RedeemInput{
		Token:        req.Token,
		TeamName:     req.TeamName,
		Urbanization: req.Urbanization,
		ColorHex:     req.ColorHex,
		CaptainName:  req.CaptainName,
		CaptainPIN:   req.CaptainPIN,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.Created(w, r, RedeemInvitationResponse{
		TeamID:       out.Team.ID,
		TournamentID: out.Team.TournamentID,
		TeamName:     out.Team.Name,
		AccessCode:   out.AccessCode,
		Captain:      ToPlayerResponse(out.Captain),
	})
}

// Login autentica a un capitan y devuelve su token de sesion.
//
// POST /api/v1/auth/captain/login (publico)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req CaptainLoginRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	out, err := h.service.Login(r.Context(), captain.LoginInput{
		AccessCode: req.AccessCode,
		Token:      req.Token,
		PIN:        req.PIN,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, CaptainLoginResponse{
		AccessToken:  out.Token,
		TeamID:       out.Team.ID,
		TournamentID: out.TournamentID,
		TeamName:     out.Team.Name,
	})
}

// teamID resuelve el equipo sobre el que opera la peticion.
//
// El capitan opera sobre su propio equipo (principal.TeamID); el admin
// puede indicar el equipo con el query param teamId.
func teamID(r *http.Request) (string, error) {
	principal, err := ports.MustPrincipal(r.Context())
	if err != nil {
		return "", err
	}
	if principal.TeamID != "" {
		return principal.TeamID, nil
	}
	if q := r.URL.Query().Get("teamId"); q != "" {
		return q, nil
	}
	return "", contract.Validation("no se pudo determinar el equipo de la operacion", map[string]any{
		"field": "teamId",
	})
}

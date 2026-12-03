package roster

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
)

// GenerateInvitation responde a
// POST /api/v1/admin/tournaments/:id/invitations.
//
// Genera un token AVAILABLE para la urbanizacion indicada. El limite de
// invitaciones activas lo valida el caso de uso contra tournament.max_teams.
func (h *Handler) GenerateInvitation(w http.ResponseWriter, r *http.Request) {
	tournamentID := chi.URLParam(r, "id")
	if tournamentID == "" {
		respond.Error(w, r, invalidTournamentID())
		return
	}

	var req GenerateInvitationRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	inv, err := h.service.GenerateToken(r.Context(), tournamentID, req.Urbanization)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.Created(w, r, toResponse(inv))
}

// ListInvitations responde a GET /api/v1/admin/tournaments/:id/invitations.
//
// Devuelve los tokens del torneo con su estado de canje, mas recientes
// primero.
func (h *Handler) ListInvitations(w http.ResponseWriter, r *http.Request) {
	tournamentID := chi.URLParam(r, "id")
	if tournamentID == "" {
		respond.Error(w, r, invalidTournamentID())
		return
	}

	items, err := h.service.ListTokens(r.Context(), tournamentID)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	out := toResponseList(items)
	respond.OK(w, r, ListInvitationsResponse{Items: out, Total: len(out)})
}

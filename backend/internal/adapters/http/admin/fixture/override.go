package fixture

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/go-chi/chi/v5"
)

// OverrideMatch gestiona PATCH /admin/matches/:matchId/override.
//
// El Admin puede corregir el marcador y/o forzar el estado. Si el partido
// deja de estar LIVE, el caso de uso detiene el reloj.
func (h *Handler) OverrideMatch(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")
	if matchID == "" {
		respond.Error(w, r, contract.Validation("matchId es obligatorio", nil))
		return
	}

	var req OverrideMatchRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	cmd := uc.OverrideCommand{Reason: req.Reason}
	if req.HomeScore != nil {
		cmd.HomeScore = req.HomeScore
	}
	if req.AwayScore != nil {
		cmd.AwayScore = req.AwayScore
	}
	if req.Status != nil {
		st := domain.Status(*req.Status)
		if !st.Valid() {
			respond.Error(w, r, contract.Validation("estado de partido no valido",
				map[string]any{"field": "status"}))
			return
		}
		cmd.Status = &st
	}

	m, err := h.svc.OverrideMatch(r.Context(), matchID, cmd, actorID(r.Context()))
	if err != nil {
		respond.Error(w, r, err)
		return
	}
	respond.OK(w, r, toMatchResponse(m))
}

package mesa

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
)

// Claim atiende POST /mesa/matches/{matchId}/claim.
//
// Reclama un rol de mesa (CLOCK o EVENTS) para el dispositivo del header
// X-Device-ID.
func (h *Handler) Claim(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")

	var req ClaimRequest
	if err := respond.DecodeJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}
	device, verr := deviceID(r)
	if verr != nil {
		respond.Error(w, r, verr)
		return
	}
	role, verr := operatorRole(req.OperatorRole)
	if verr != nil {
		respond.Error(w, r, verr)
		return
	}

	ctx := ports.WithIdentity(r.Context(), contract.Identity{DeviceID: device, OperatorRole: role})
	m, err := h.svc.Claim(ctx, matchID, role, device)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, ClaimResponse{
		Match:        matchSnapshot(m, h.svc.Now()),
		OperatorRole: string(role),
		DeviceID:     device,
	})
}

// Clock atiende POST /mesa/matches/{matchId}/clock.
//
// Comandos: START, PAUSE, SWITCH_PERIOD, TIMEOUT y FINISH.
func (h *Handler) Clock(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")

	var req ClockCommandRequest
	if err := respond.DecodeJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}
	device, verr := deviceID(r)
	if verr != nil {
		respond.Error(w, r, verr)
		return
	}
	mutation, verr := mutationID(req.ClientMutationID)
	if verr != nil {
		respond.Error(w, r, verr)
		return
	}
	role, verr := operatorRole(req.OperatorRole)
	if verr != nil {
		respond.Error(w, r, verr)
		return
	}

	cmd := mesa.Command{
		MatchID:             matchID,
		Kind:                match.CommandKind(strings.ToUpper(strings.TrimSpace(req.Command))),
		ClientMutationID:    mutation,
		DeviceID:            device,
		OperatorRole:        role,
		ClientOccurredAtMS:  req.ClientOccurredAtMS,
		LocalMatchElapsedMS: req.LocalMatchElapsedMS,
		TeamID:              req.TeamID,
		MVPPlayerID:         req.MVPPlayerID,
	}

	ctx := ports.WithIdentity(r.Context(), contract.Identity{DeviceID: device, OperatorRole: role})
	res, err := h.svc.Clock(ctx, cmd)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, commandResponse(res, h.svc.Now()))
}

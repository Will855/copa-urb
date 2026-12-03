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

// Sync atiende POST /mesa/matches/{matchId}/sync.
//
// Aplica el lote de mutaciones offline. El resultado es por mutacion:
// APPLIED, REJECTED_CONFLICT o REJECTED_MATCH_FINISHED.
func (h *Handler) Sync(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")

	var req SyncRequest
	if err := respond.DecodeJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}
	device, err := deviceID(r)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	mutations := make([]mesa.SyncMutation, 0, len(req.Mutations))
	for i, mu := range req.Mutations {
		mutation, err := mutationID(mu.ClientMutationID)
		if err != nil {
			respond.Error(w, r, err.WithDetails(map[string]any{"index": i}))
			return
		}
		role, err := operatorRole(mu.OperatorRole)
		if err != nil {
			respond.Error(w, r, err.WithDetails(map[string]any{"index": i}))
			return
		}
		// El header X-Device-ID manda sobre el deviceId del cuerpo.
		muDevice := device
		if mu.DeviceID == "" {
			mu.DeviceID = muDevice
		}
		mutations = append(mutations, mesa.SyncMutation{
			ClientMutationID:    mutation,
			Kind:                match.CommandKind(strings.ToUpper(strings.TrimSpace(mu.Command))),
			OperatorRole:        role,
			DeviceID:            mu.DeviceID,
			ClientOccurredAtMS:  mu.ClientOccurredAtMS,
			LocalMatchElapsedMS: mu.LocalMatchElapsedMS,
			TeamID:              mu.TeamID,
			PlayerID:            mu.PlayerID,
			EventID:             mu.EventID,
			MVPPlayerID:         mu.MVPPlayerID,
		})
	}

	ctx := ports.WithIdentity(r.Context(), contract.Identity{DeviceID: device})
	results, err := h.svc.Sync(ctx, matchID, mutations)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	out := make([]SyncMutationResult, 0, len(results))
	for _, res := range results {
		out = append(out, SyncMutationResult{
			ClientMutationID: res.ClientMutationID,
			Status:           string(res.Status),
			StateVersion:     res.StateVersion,
			Duplicate:        res.Duplicate,
			Message:          res.Message,
		})
	}

	respond.OK(w, r, SyncResponse{Results: out})
}

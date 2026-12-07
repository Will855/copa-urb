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

// AddEvent atiende POST /mesa/matches/{matchId}/events.
//
// Eventos: GOAL, FOUL, YELLOW y RED.
func (h *Handler) AddEvent(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")

	var req AddEventRequest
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
		Kind:                match.CommandKind(strings.ToUpper(strings.TrimSpace(req.EventType))),
		ClientMutationID:    mutation,
		DeviceID:            device,
		OperatorRole:        role,
		ClientOccurredAtMS:  req.ClientOccurredAtMS,
		LocalMatchElapsedMS: req.LocalMatchElapsedMS,
		TeamID:              req.TeamID,
		PlayerID:            req.PlayerID,
	}

	ctx := ports.WithIdentity(r.Context(), contract.Identity{DeviceID: device, OperatorRole: role})
	res, err := h.svc.AddEvent(ctx, cmd)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, commandResponse(res, h.svc.Now()))
}

// UndoEvent atiende POST /mesa/matches/{matchId}/events/{eventId}/undo.
//
// Anula logicamente el evento y revierte el marcador.
func (h *Handler) UndoEvent(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")
	eventID := chi.URLParam(r, "eventId")

	var req UndoEventRequest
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
		MatchID:            matchID,
		Kind:               match.CommandUndo,
		ClientMutationID:   mutation,
		DeviceID:           device,
		OperatorRole:       role,
		ClientOccurredAtMS: req.ClientOccurredAtMS,
		EventID:            eventID,
	}

	ctx := ports.WithIdentity(r.Context(), contract.Identity{DeviceID: device, OperatorRole: role})
	res, err := h.svc.Undo(ctx, cmd)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, commandResponse(res, h.svc.Now()))
}

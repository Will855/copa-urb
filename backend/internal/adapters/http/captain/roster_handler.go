package captain

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// GetTeam devuelve la plantilla del equipo y el estado del plazo.
//
// GET /api/v1/captain/team
func (h *Handler) GetTeam(w http.ResponseWriter, r *http.Request) {
	id, err := teamID(r)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	view, err := h.service.GetTeamView(r.Context(), id)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	players := make([]PlayerResponse, 0, len(view.Players))
	for _, p := range view.Players {
		players = append(players, ToPlayerResponse(p))
	}

	respond.OK(w, r, RosterResponse{
		Team:                    ToTeamResponse(view.Team),
		Players:                 players,
		RegistrationDeadlineUTC: view.RegistrationDeadlineUTC,
		RegistrationOpen:        view.RegistrationOpen,
		MaxPlayers:              view.MaxPlayers,
		MinPlayers:              view.MinPlayers,
	})
}

// CreatePlayer inscribe un jugador en la plantilla.
//
// POST /api/v1/captain/players
func (h *Handler) CreatePlayer(w http.ResponseWriter, r *http.Request) {
	id, err := teamID(r)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	var req CreatePlayerRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	player, err := h.service.AddPlayer(r.Context(), id, captain.CreatePlayerInput{
		FullName:     req.FullName,
		JerseyNumber: req.JerseyNumber,
		IsGoalkeeper: req.IsGoalkeeper,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.Created(w, r, ToPlayerResponse(player))
}

// UpdatePlayer edita un jugador o transfiere la capitania.
//
// PATCH /api/v1/captain/players/:playerId
func (h *Handler) UpdatePlayer(w http.ResponseWriter, r *http.Request) {
	id, err := teamID(r)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	var req UpdatePlayerRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	player, err := h.service.UpdatePlayer(r.Context(), id, chi.URLParam(r, "playerId"), captain.UpdatePlayerInput{
		FullName:     req.FullName,
		JerseyNumber: req.JerseyNumber,
		IsGoalkeeper: req.IsGoalkeeper,
		IsCaptain:    req.IsCaptain,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, ToPlayerResponse(player))
}

// DeletePlayer elimina un jugador de la plantilla.
//
// DELETE /api/v1/captain/players/:playerId
func (h *Handler) DeletePlayer(w http.ResponseWriter, r *http.Request) {
	id, err := teamID(r)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	if err := h.service.DeletePlayer(r.Context(), id, chi.URLParam(r, "playerId")); err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.NoContent(w, r)
}

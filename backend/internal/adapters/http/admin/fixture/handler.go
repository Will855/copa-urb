package fixture

import (
	"context"
	"net/http"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/go-chi/chi/v5"
)

// MatchService es el caso de uso que consume el handler.
//
// El adaptador define la interfaz minima que necesita (patron
// "consumer owns the interface"), de modo que el handler queda delgado y
// testeable sin base de datos.
type MatchService interface {
	CreateMatch(ctx context.Context, cmd uc.CreateMatchCommand) (domain.Match, error)
	GenerateRoundRobin(ctx context.Context, cmd uc.RoundRobinCommand) (uc.RoundRobinResult, error)
	OverrideMatch(ctx context.Context, matchID string, cmd uc.OverrideCommand, actorID string) (domain.Match, error)
	ListMatches(ctx context.Context, q uc.MatchQuery) ([]domain.Match, error)
	GetMatchDetail(ctx context.Context, matchID string) (domain.MatchDetail, error)
}

// Handler expone la administracion del calendario de partidos.
type Handler struct {
	svc MatchService
}

// NewHandler crea el handler de administracion de partidos.
func NewHandler(deps Deps) *Handler {
	return &Handler{svc: deps.Service}
}

// CreateMatch gestiona POST /admin/tournaments/:id/matches.
func (h *Handler) CreateMatch(w http.ResponseWriter, r *http.Request) {
	tournamentID := chi.URLParam(r, "id")
	if tournamentID == "" {
		respond.Error(w, r, contract.Validation("tournamentId es obligatorio", nil))
		return
	}

	var req CreateMatchRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	scheduledAt, err := parseTime(req.ScheduledAtUtc, "scheduledAtUtc")
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	m, err := h.svc.CreateMatch(r.Context(), uc.CreateMatchCommand{
		TournamentID:   tournamentID,
		Phase:          req.Phase,
		ScheduledAtUTC: scheduledAt,
		HomeTeamID:     req.HomeTeamId,
		AwayTeamID:     req.AwayTeamId,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}
	respond.Created(w, r, toMatchResponse(m))
}

// GenerateRoundRobin gestiona
// POST /admin/tournaments/:id/matches/round-robin.
func (h *Handler) GenerateRoundRobin(w http.ResponseWriter, r *http.Request) {
	tournamentID := chi.URLParam(r, "id")
	if tournamentID == "" {
		respond.Error(w, r, contract.Validation("tournamentId es obligatorio", nil))
		return
	}

	var req RoundRobinRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	startsAt, err := parseTime(req.StartsAtUtc, "startsAtUtc")
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	res, err := h.svc.GenerateRoundRobin(r.Context(), uc.RoundRobinCommand{
		TournamentID:         tournamentID,
		Phase:                req.Phase,
		StartsAtUTC:          startsAt,
		RoundIntervalMinutes: req.RoundIntervalMinutes,
		TeamIDs:              req.TeamIds,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}
	respond.Created(w, r, RoundRobinResponse{
		Phase:    res.Phase,
		Created:  res.Created,
		MatchIds: res.MatchIDs,
	})
}

// actorID devuelve el identificador del administrador autenticado.
func actorID(ctx context.Context) string {
	principal, err := ports.MustPrincipal(ctx)
	if err != nil {
		return ""
	}
	return principal.UserID
}

// parseTime convierte una fecha RFC 3339 en un instante UTC.
//
// Una cadena vacia significa "sin fecha indicada" y no es un error: el
// generador de round-robin la sustituye por el instante actual.
func parseTime(value, field string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, contract.Validation("fecha invalida, se espera RFC 3339",
			map[string]any{"field": field})
	}
	return t.UTC(), nil
}

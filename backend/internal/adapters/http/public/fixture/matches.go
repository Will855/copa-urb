package fixture

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
)

// ListMatches responde a GET /api/v1/tournaments/:slug/matches.
//
// Devuelve el calendario completo del torneo (con nombres de equipo, marcador,
// estado y fecha) y el partido en vivo destacado si existe. Se puede filtrar
// por estado con ?status=SCHEDULED|LIVE|FINISHED.
func (h *Handler) ListMatches(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		respond.Error(w, r, invalidSlug())
		return
	}

	tournament, err := h.tournaments.GetBySlug(r.Context(), slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	names, err := h.teamNames(r, slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	matches, err := h.matches.ListMatches(r.Context(), uc.MatchQuery{
		TournamentID: tournament.ID,
		Status:       r.URL.Query().Get("status"),
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OK(w, r, ScheduleResponse{
		TournamentID:   tournament.ID,
		TournamentName: tournament.Name,
		Slug:           tournament.Slug,
		LiveMatch:      liveMatch(matches, names),
		Matches:        toMatchResponseList(matches, names),
	})
}

// GetMatchDetail responde a
// GET /api/v1/tournaments/:slug/matches/:matchId.
//
// Devuelve el acta del partido con su linea de tiempo de eventos. El partido
// debe pertenecer al torneo del slug: si no, el caso de uso responde NOT_FOUND.
func (h *Handler) GetMatchDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		respond.Error(w, r, invalidSlug())
		return
	}

	matchID := chi.URLParam(r, "matchId")
	if matchID == "" {
		respond.Error(w, r, invalidMatchID())
		return
	}

	tournament, err := h.tournaments.GetBySlug(r.Context(), slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	names, err := h.teamNames(r, slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	detail, err := h.matches.GetMatchDetailForTournament(r.Context(), tournament.ID, matchID)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OK(w, r, toDetailResponse(detail, names))
}

// teamNames resuelve el directorio de nombres de equipo del torneo.
//
// La entidad de partido solo guarda identificadores, asi que los nombres se
// piden al caso de uso de standings, que ya expone un equipo por fila de la
// tabla (incluidos los que aun no han jugado).
func (h *Handler) teamNames(r *http.Request, slug string) (map[string]string, error) {
	result, err := h.teams.GetStandings(r.Context(), slug)
	if err != nil {
		return nil, err
	}

	names := make(map[string]string, len(result.Rows))
	for _, row := range result.Rows {
		names[row.TeamID] = row.TeamName
	}
	return names, nil
}

// liveMatch devuelve el partido en curso destacado, si lo hay.
//
// El calendario llega ordenado por fecha, asi que se destaca el LIVE mas
// antiguo: es el que empezo antes y sigue abierto.
func liveMatch(matches []domain.Match, teamNames map[string]string) *MatchResponse {
	for _, m := range matches {
		if m.Status == domain.StatusLive {
			out := toMatchResponse(m, teamNames)
			return &out
		}
	}
	return nil
}

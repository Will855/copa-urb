package fixture

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/go-chi/chi/v5"
)

// ListMatches gestiona GET /admin/tournaments/:id/matches.
//
// Devuelve el calendario del torneo, opcionalmente filtrado por estado
// (?status=SCHEDULED|LIVE|FINISHED).
func (h *Handler) ListMatches(w http.ResponseWriter, r *http.Request) {
	tournamentID := chi.URLParam(r, "id")
	if tournamentID == "" {
		respond.Error(w, r, contract.Validation("tournamentId es obligatorio", nil))
		return
	}

	q := uc.MatchQuery{
		TournamentID: tournamentID,
		Status:       r.URL.Query().Get("status"),
		Limit:        respond.QueryInt(r, "limit", 0),
		Offset:       respond.QueryInt(r, "offset", 0),
	}

	matches, err := h.svc.ListMatches(r.Context(), q)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	out := make([]MatchResponse, 0, len(matches))
	for _, m := range matches {
		out = append(out, toMatchResponse(m))
	}
	respond.OK(w, r, out)
}

// GetMatchDetail gestiona GET /admin/matches/:matchId.
//
// Devuelve el partido con su linea de tiempo de eventos.
func (h *Handler) GetMatchDetail(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "matchId")
	if matchID == "" {
		respond.Error(w, r, contract.Validation("matchId es obligatorio", nil))
		return
	}

	detail, err := h.svc.GetMatchDetail(r.Context(), matchID)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	events := make([]MatchEventResponse, 0, len(detail.Events))
	for _, ev := range detail.Events {
		events = append(events, toMatchEventResponse(ev))
	}
	respond.OK(w, r, MatchDetailResponse{
		Match:  toMatchResponse(detail.Match),
		Events: events,
	})
}

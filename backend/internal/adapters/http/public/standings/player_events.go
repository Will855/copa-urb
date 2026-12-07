package standings

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
)

// PlayerEvents responde GET /tournaments/{slug}/players/{playerId}/events.
//
// Devuelve el reporte del jugador: sus eventos de mesa (anulados incluidos)
// y si fue MVP, agrupados por partido del mas reciente al mas antiguo.
func (h *Handler) PlayerEvents(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	playerID := chi.URLParam(r, "playerId")

	result, err := h.svc.GetPlayerEvents(r.Context(), slug, playerID)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OK(w, r, newPlayerEventsResponse(result))
}

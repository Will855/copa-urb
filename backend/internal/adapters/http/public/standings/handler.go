// Package standings expone las vistas publicas del modulo: tabla de
// posiciones, directorio de jugadores y cuadro de honor.
//
// Los handlers son delgados: traducen HTTP a caso de uso y el caso de uso
// al envelope JSON. Sin logica de negocio.
package standings

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// CacheControl es el encabezado de cache de las vistas publicas.
//
// La ventana es corta porque la tabla cambia en cada gol; el
// stale-while-revalidate evita esperas visibles mientras se refresca.
const CacheControl = "public, max-age=3, stale-while-revalidate=10"

// Service es la interfaz del caso de uso que consume el handler.
//
// La define el consumidor: el handler no depende de la implementacion.
type Service interface {
	GetStandings(ctx context.Context, slug string) (*usecase.StandingsResult, error)
	GetPlayers(ctx context.Context, slug string, q usecase.PlayersQuery) (*usecase.PlayersResult, error)
	GetAwards(ctx context.Context, slug string) (*usecase.AwardsResult, error)
	GetPlayerEvents(ctx context.Context, slug, playerID string) (*usecase.PlayerEventsResult, error)
}

// Deps son las dependencias del handler.
type Deps struct {
	// Service es el caso de uso de standings.
	Service Service
}

// Handler atiende las vistas publicas de standings.
type Handler struct {
	svc Service
}

// NewHandler construye el handler.
func NewHandler(deps Deps) *Handler {
	return &Handler{svc: deps.Service}
}

// Standings responde GET /tournaments/{slug}/standings.
func (h *Handler) Standings(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	result, err := h.svc.GetStandings(r.Context(), slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OK(w, r, newStandingsResponse(result))
}

// Players responde GET /tournaments/{slug}/players.
//
// Filtros: ?teamId=&q=&limit=&offset=
func (h *Handler) Players(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	query := usecase.PlayersQuery{
		TeamID: strings.TrimSpace(r.URL.Query().Get("teamId")),
		Q:      strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:  respond.QueryInt(r, "limit", 0),
		Offset: respond.QueryInt(r, "offset", 0),
	}

	result, err := h.svc.GetPlayers(r.Context(), slug, query)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OKWithMeta(w, r, newPlayersResponse(result), contract.Meta{
		Page: &contract.Page{
			Limit:  result.Limit,
			Offset: result.Offset,
			Total:  result.Total,
		},
	})
}

// Awards responde GET /tournaments/{slug}/awards.
func (h *Handler) Awards(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	result, err := h.svc.GetAwards(r.Context(), slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", CacheControl)
	respond.OK(w, r, newAwardsResponse(result))
}

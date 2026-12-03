// Package news expone los endpoints HTTP de noticias y del Portal Home.
//
// El handler es un adaptador delgado: decodifica, delega en el caso de uso
// y escribe el envelope. No contiene reglas de negocio.
package news

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/usecase/news"
	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// Deps son las dependencias del handler.
type Deps struct {
	// News es el caso de uso de noticias.
	News *news.Service
	// Public es el caso de uso del agregado de portada y la hora del servidor.
	Public *public.Service
}

// Handler atiende las peticiones HTTP del modulo.
type Handler struct {
	news   *news.Service
	public *public.Service
}

// NewHandler construye el handler con sus dependencias.
func NewHandler(deps Deps) *Handler {
	return &Handler{news: deps.News, public: deps.Public}
}

// ListNews responde GET /api/v1/news.
//
// Filtros: tournamentSlug (incluye las noticias globales) y category.
// Paginacion: limit y offset, con el total en meta.page.
func (h *Handler) ListNews(w http.ResponseWriter, r *http.Request) {
	filter := news.ListFilter{
		TournamentSlug: r.URL.Query().Get("tournamentSlug"),
		Category:       r.URL.Query().Get("category"),
		Limit:          respond.QueryInt(r, "limit", news.DefaultLimit),
		Offset:         respond.QueryInt(r, "offset", 0),
	}

	items, total, err := h.news.ListPublished(r.Context(), filter)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	data := make([]NewsResponse, 0, len(items))
	for _, item := range items {
		data = append(data, toNewsResponse(item))
	}

	respond.OKWithMeta(w, r, data, news.PageMeta(filter, total))
}

// Home responde GET /api/v1/home.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	home, err := h.public.GetHome(r.Context())
	if err != nil {
		respond.Error(w, r, err)
		return
	}
	respond.OK(w, r, toHomeResponse(home))
}

// Time responde GET /api/v1/time.
func (h *Handler) Time(w http.ResponseWriter, r *http.Request) {
	t := h.public.GetTime()
	respond.OK(w, r, TimeResponse{
		ServerTimeUTC: t.ServerTimeUTC,
		UnixMS:         t.UnixMS,
	})
}

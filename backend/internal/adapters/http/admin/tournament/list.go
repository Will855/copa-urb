package tournament

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// List responde a GET /api/v1/admin/tournaments.
//
// Admite filtros por estado y busqueda por nombre o slug (?q=).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter := uc.ListFilter{
		Query:  r.URL.Query().Get("q"),
		Limit:  respond.QueryInt(r, "limit", 50),
		Offset: respond.QueryInt(r, "offset", 0),
	}

	if raw := r.URL.Query().Get("status"); raw != "" {
		status := domainStatus(raw)
		if status == "" {
			respond.Error(w, r, invalidStatus(raw))
			return
		}
		filter.Status = &status
	}

	items, err := h.service.List(r.Context(), filter)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, ListTournamentsResponse{
		Items: toResponseList(items),
		Total: len(items),
	})
}

// GetBySlug responde a GET /api/v1/tournaments/:slug.
//
// Es la vista publica de la configuracion del torneo: el frontend la usa
// para mostrar las reglas vigentes (tiempos, faltas, tarjetas, desempates).
func (h *Handler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		respond.Error(w, r, invalidSlug())
		return
	}

	t, err := h.service.GetBySlug(r.Context(), slug)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, toResponse(*t))
}

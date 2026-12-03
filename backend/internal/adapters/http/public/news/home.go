package news

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
)

// Home responde GET /api/v1/home.
//
// Devuelve el agregado cacheado de portada: partidos en vivo, torneos
// activos/proximos y ultimas noticias publicadas.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	home, err := h.public.GetHome(r.Context())
	if err != nil {
		respond.Error(w, r, err)
		return
	}
	respond.OK(w, r, toHomeResponse(home))
}

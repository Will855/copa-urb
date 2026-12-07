package news

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
)

// Time responde GET /api/v1/time.
//
// Devuelve la hora autoritativa del servidor en UTC para que el frontend
// calcule el clock skew del cronometro.
func (h *Handler) Time(w http.ResponseWriter, r *http.Request) {
	t := h.public.GetTime()
	respond.OK(w, r, TimeResponse{
		ServerTimeUTC: t.ServerTimeUTC,
		UnixMS:        t.UnixMS,
	})
}

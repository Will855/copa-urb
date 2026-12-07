package tournament

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// Handler expone los endpoints de administracion de torneos.
//
// No contiene logica de negocio: traduce HTTP <-> caso de uso.
type Handler struct {
	service *uc.Service
	tokens  ports.TokenService
}

// Deps son las dependencias del handler.
type Deps struct {
	// Service orquesta los casos de uso del modulo.
	Service *uc.Service
	// Tokens verifica el access token. Si es nil se asume que el
	// middleware de autenticacion ya se aplico en el router padre.
	Tokens ports.TokenService
}

// NewHandler crea el handler de administracion de torneos.
func NewHandler(deps Deps) *Handler {
	return &Handler{service: deps.Service, tokens: deps.Tokens}
}

// Create responde a POST /api/v1/admin/tournaments.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateTournamentRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	in, err := toCreateInput(req)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	created, err := h.service.Create(r.Context(), in)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.Created(w, r, toResponse(*created))
}

// UpdateConfig responde a PATCH /api/v1/admin/tournaments/:id/config.
func (h *Handler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.Error(w, r, invalidTournamentID())
		return
	}

	var req UpdateConfigRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	patch, err := toConfigPatch(req)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	updated, err := h.service.UpdateConfig(r.Context(), id, patch)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, toResponse(*updated))
}

// GetByID responde a GET /api/v1/admin/tournaments/:id.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.Error(w, r, invalidTournamentID())
		return
	}

	t, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, toResponse(*t))
}

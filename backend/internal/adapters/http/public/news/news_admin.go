package news

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/news"
)

// CreateNews responde POST /api/v1/admin/news.
func (h *Handler) CreateNews(w http.ResponseWriter, r *http.Request) {
	var req CreateNewsRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	principal, err := ports.MustPrincipal(r.Context())
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	created, err := h.news.Create(r.Context(), news.CreateInput{
		Title:          req.Title,
		Slug:           req.Slug,
		Category:       req.Category,
		Summary:        req.Summary,
		BodyMD:         req.BodyMD,
		TournamentSlug: req.TournamentSlug,
		AuthorUserID:   principal.UserID,
		IsPinned:       req.IsPinned,
		IsPublished:    req.IsPublished,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.Created(w, r, toNewsResponse(created))
}

// UpdateNews responde PATCH /api/v1/admin/news/:newsId.
func (h *Handler) UpdateNews(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "newsId")
	if id == "" {
		respond.Error(w, r, contract.Validation("falta el identificador de la noticia", nil))
		return
	}

	var req UpdateNewsRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	updated, err := h.news.Update(r.Context(), id, news.UpdateInput{
		Title:          req.Title,
		Category:       req.Category,
		Summary:        req.Summary,
		BodyMD:         req.BodyMD,
		IsPinned:       req.IsPinned,
		IsPublished:    req.IsPublished,
		TournamentSlug: req.TournamentSlug,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, toNewsResponse(updated))
}

// DeleteNews responde DELETE /api/v1/admin/news/:newsId.
func (h *Handler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "newsId")
	if id == "" {
		respond.Error(w, r, contract.Validation("falta el identificador de la noticia", nil))
		return
	}

	if err := h.news.Delete(r.Context(), id); err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.NoContent(w, r)
}

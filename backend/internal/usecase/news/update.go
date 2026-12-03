package news

import (
	"context"
	"strings"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// UpdateInput describe una edicion parcial de una noticia.
//
// Los punteros permiten distinguir "campo no enviado" de "campo enviado con
// valor cero" (por ejemplo isPinned=false).
type UpdateInput struct {
	Title          *string
	Category       *string
	Summary        *string
	BodyMD         *string
	IsPinned       *bool
	IsPublished    *bool
	TournamentSlug *string
}

// Update aplica una edicion parcial sobre la noticia existente.
//
// El slug no se edita aqui: es la identidad estable de la noticia y su
// unicidad es global.
func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (domainnews.NewsPost, error) {
	post, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}

	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return domainnews.NewsPost{}, domainnews.ErrEmptyTitle()
		}
		post.Title = title
	}

	if in.Summary != nil {
		summary := strings.TrimSpace(*in.Summary)
		if summary == "" {
			return domainnews.NewsPost{}, domainnews.ErrEmptySummary()
		}
		post.Summary = summary
	}

	if in.BodyMD != nil {
		body := strings.TrimSpace(*in.BodyMD)
		if body == "" {
			return domainnews.NewsPost{}, domainnews.ErrEmptyBody()
		}
		post.BodyMD = body
	}

	if in.Category != nil {
		category, ok := domainnews.ParseCategory(strings.ToUpper(strings.TrimSpace(*in.Category)))
		if !ok {
			return domainnews.NewsPost{}, domainnews.ErrInvalidCategory(*in.Category)
		}
		post.Category = category
	}

	if in.IsPinned != nil {
		post.IsPinned = *in.IsPinned
	}

	if in.TournamentSlug != nil {
		slug := strings.TrimSpace(*in.TournamentSlug)
		if slug == "" {
			post.TournamentID = nil
		} else {
			tid, err := s.repo.TournamentIDBySlug(ctx, slug)
			if err != nil {
				return domainnews.NewsPost{}, err
			}
			post.TournamentID = &tid
		}
	}

	// Publicar o despublicar forma parte de la misma edicion: si el
	// estado cambia se aplica la transicion completa (incluida la fecha).
	publicationChanged := false
	if in.IsPublished != nil {
		publicationChanged, err = s.setPublicationState(&post, *in.IsPublished)
		if err != nil {
			return domainnews.NewsPost{}, err
		}
	}

	if err := post.CheckPublishInvariant(); err != nil {
		return domainnews.NewsPost{}, err
	}

	updated, err := s.repo.Update(ctx, post)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}

	if publicationChanged {
		s.publishNewsEvent(updated, updated.IsPublished)
	}
	return updated, nil
}

// Delete elimina la noticia indicada.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return notFoundOrNil(err)
	}
	return nil
}

// SetPinned fija o quita el anclaje de la noticia en portada.
func (s *Service) SetPinned(ctx context.Context, id string, pinned bool) (domainnews.NewsPost, error) {
	return s.Update(ctx, id, UpdateInput{IsPinned: &pinned})
}

// ErrUnknownField build a validation error for an unknown field.
func ErrUnknownField(field string) *contract.AppError {
	return contract.Validation("campo desconocido: "+field, map[string]any{"field": field})
}

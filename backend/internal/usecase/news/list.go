package news

import (
	"context"
	"strings"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Limites de paginacion del listado publico de noticias.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// ListFilter describe el filtro del listado publico.
//
// TournamentSlug selecciona las noticias del torneo indicado MAS las
// globales (tournament_id IS NULL), que son visibles para todos.
type ListFilter struct {
	TournamentSlug string
	Category       string
	Limit          int
	Offset         int
}

// Normalize aplica los limites por defecto y sanea los filtros.
func (f ListFilter) Normalize() ListFilter {
	out := f
	out.TournamentSlug = strings.TrimSpace(out.TournamentSlug)
	out.Category = strings.ToUpper(strings.TrimSpace(out.Category))
	if out.Limit <= 0 {
		out.Limit = DefaultLimit
	}
	if out.Limit > MaxLimit {
		out.Limit = MaxLimit
	}
	if out.Offset < 0 {
		out.Offset = 0
	}
	return out
}

// ListPublished devuelve las noticias publicadas que cumplen el filtro.
func (s *Service) ListPublished(ctx context.Context, f ListFilter) ([]domainnews.NewsPost, int, error) {
	f = f.Normalize()

	if f.Category != "" {
		if _, ok := domainnews.ParseCategory(f.Category); !ok {
			return nil, 0, domainnews.ErrInvalidCategory(f.Category)
		}
	}

	return s.repo.ListPublished(ctx, f)
}

// PageMeta construye los metadatos de paginacion del envelope.
func PageMeta(f ListFilter, total int) contract.Meta {
	f = f.Normalize()
	return contract.Meta{
		Page: &contract.Page{
			Limit:  f.Limit,
			Offset: f.Offset,
			Total:  total,
		},
	}
}

package news

import (
	"context"
	"fmt"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	ucnews "github.com/copaurb/futsalpro/backend/internal/usecase/news"
)

// ListPublished devuelve las noticias publicadas que cumplen el filtro.
//
// El filtro de torneo incluye SIEMPRE las noticias globales
// (tournament_id IS NULL): son comunicados de toda la plataforma y deben
// verse en cualquier torneo.
//
// El orden es is_pinned DESC, published_at_utc DESC, que corresponde al
// indice idx_news_posts_published.
func (r *Repository) ListPublished(ctx context.Context, f ucnews.ListFilter) ([]domainnews.NewsPost, int, error) {
	f = f.Normalize()

	const where = `WHERE is_published = TRUE
		AND ($1 = '' OR category = $1)
		AND ($2 = '' OR tournament_id IS NULL
			OR tournament_id = (SELECT id FROM tournaments WHERE slug = $2))`

	const q = `SELECT ` + newsColumns + ` FROM news_posts ` + where + `
		ORDER BY is_pinned DESC, published_at_utc DESC
		LIMIT $3 OFFSET $4`

	rows, err := r.q(ctx).Query(ctx, q, f.Category, f.TournamentSlug, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("news: no se pudo listar las noticias: %w", err)
	}
	defer rows.Close()

	items := make([]domainnews.NewsPost, 0, f.Limit)
	for rows.Next() {
		post, err := scanNews(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("news: no se pudo mapear la noticia: %w", err)
		}
		items = append(items, post)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("news: error al iterar las noticias: %w", err)
	}

	total, err := r.countPublished(ctx, f)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// countPublished cuenta las noticias que cumplen el filtro, para el
// envelope Meta.Page.
func (r *Repository) countPublished(ctx context.Context, f ucnews.ListFilter) (int, error) {
	const q = `SELECT COUNT(*) FROM news_posts
		WHERE is_published = TRUE
		AND ($1 = '' OR category = $1)
		AND ($2 = '' OR tournament_id IS NULL
			OR tournament_id = (SELECT id FROM tournaments WHERE slug = $2))`

	var total int
	if err := r.q(ctx).QueryRow(ctx, q, f.Category, f.TournamentSlug).Scan(&total); err != nil {
		return 0, fmt.Errorf("news: no se pudo contar las noticias: %w", err)
	}
	return total, nil
}

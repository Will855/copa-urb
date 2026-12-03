package news

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// LatestPublishedNews devuelve las noticias publicadas mas recientes.
//
// El orden es is_pinned DESC, published_at_utc DESC: primero las fijadas,
// despues las mas nuevas.
func (r *HomeRepository) LatestPublishedNews(ctx context.Context, limit int) ([]public.NewsItem, error) {
	const q = `SELECT id, tournament_id, title, slug, category, summary,
			is_pinned, published_at_utc
		FROM news_posts
		WHERE is_published = TRUE
		ORDER BY is_pinned DESC, published_at_utc DESC
		LIMIT $1`

	rows, err := r.q(ctx).Query(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("news: no se pudieron leer las noticias recientes: %w", err)
	}
	defer rows.Close()

	out := make([]public.NewsItem, 0, limit)
	for rows.Next() {
		var (
			item        public.NewsItem
			tournament  pgtype.UUID
			publishedAt pgtype.Timestamptz
		)
		err := rows.Scan(
			&item.ID, &tournament, &item.Title, &item.Slug, &item.Category,
			&item.Summary, &item.IsPinned, &publishedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("news: no se pudo mapear la noticia: %w", err)
		}
		item.TournamentID = uuidPtr(tournament)
		if publishedAt.Valid {
			item.PublishedAtUTC = publishedAt.Time.UTC()
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("news: error al iterar las noticias recientes: %w", err)
	}
	return out, nil
}

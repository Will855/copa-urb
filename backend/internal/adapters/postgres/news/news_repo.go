package news

import (
	"context"
	"errors"
	"fmt"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// columnas de news_posts en el orden usado por el mapper.
const newsColumns = `id, tournament_id, author_user_id, title, slug, category,
	summary, body_md, is_pinned, is_published, published_at_utc,
	created_at_utc, updated_at_utc`

// Create inserta la noticia y devuelve la entidad persistida.
func (r *Repository) Create(ctx context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	const q = `INSERT INTO news_posts
		(tournament_id, author_user_id, title, slug, category, summary, body_md,
		 is_pinned, is_published, published_at_utc, created_at_utc, updated_at_utc)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())
		RETURNING ` + newsColumns

	row := r.q(ctx).QueryRow(ctx, q,
		post.TournamentID,
		post.AuthorUserID,
		post.Title,
		post.Slug,
		post.Category.String(),
		post.Summary,
		post.BodyMD,
		post.IsPinned,
		post.IsPublished,
		post.PublishedAtUTC,
	)

	out, err := scanNews(row)
	if err != nil {
		return domainnews.NewsPost{}, translateError(err, "no se pudo crear la noticia")
	}
	return out, nil
}

// Update guarda los campos editables de la noticia.
func (r *Repository) Update(ctx context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	const q = `UPDATE news_posts SET
		tournament_id = $1,
		title = $2,
		category = $3,
		summary = $4,
		body_md = $5,
		is_pinned = $6,
		is_published = $7,
		published_at_utc = $8,
		updated_at_utc = now()
		WHERE id = $9
		RETURNING ` + newsColumns

	row := r.q(ctx).QueryRow(ctx, q,
		post.TournamentID,
		post.Title,
		post.Category.String(),
		post.Summary,
		post.BodyMD,
		post.IsPinned,
		post.IsPublished,
		post.PublishedAtUTC,
		post.ID,
	)

	out, err := scanNews(row)
	if err != nil {
		if errors.Is(err, pgxNoRows) {
			return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
		}
		return domainnews.NewsPost{}, translateError(err, "no se pudo actualizar la noticia")
	}
	return out, nil
}

// GetByID devuelve la noticia con ese id.
func (r *Repository) GetByID(ctx context.Context, id string) (domainnews.NewsPost, error) {
	const q = `SELECT ` + newsColumns + ` FROM news_posts WHERE id = $1`

	out, err := scanNews(r.q(ctx).QueryRow(ctx, q, id))
	if err != nil {
		if errors.Is(err, pgxNoRows) {
			return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
		}
		return domainnews.NewsPost{}, fmt.Errorf("news: no se pudo leer la noticia: %w", err)
	}
	return out, nil
}

// GetBySlug devuelve la noticia con ese slug.
func (r *Repository) GetBySlug(ctx context.Context, slug string) (domainnews.NewsPost, error) {
	const q = `SELECT ` + newsColumns + ` FROM news_posts WHERE slug = $1`

	out, err := scanNews(r.q(ctx).QueryRow(ctx, q, slug))
	if err != nil {
		if errors.Is(err, pgxNoRows) {
			return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
		}
		return domainnews.NewsPost{}, fmt.Errorf("news: no se pudo leer la noticia por slug: %w", err)
	}
	return out, nil
}

// Delete elimina la noticia indicada.
func (r *Repository) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM news_posts WHERE id = $1`

	tag, err := r.q(ctx).Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("news: no se pudo eliminar la noticia: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return contract.NotFound("la noticia no existe")
	}
	return nil
}

// TournamentIDBySlug resuelve el id de un torneo por su slug.
func (r *Repository) TournamentIDBySlug(ctx context.Context, slug string) (string, error) {
	const q = `SELECT id FROM tournaments WHERE slug = $1`

	var id string
	if err := r.q(ctx).QueryRow(ctx, q, slug).Scan(&id); err != nil {
		if errors.Is(err, pgxNoRows) {
			return "", contract.NotFound("el torneo no existe")
		}
		return "", fmt.Errorf("news: no se pudo resolver el torneo por slug: %w", err)
	}
	return id, nil
}

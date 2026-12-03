package news

import (
	"context"
	"strings"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// CreateInput describe una noticia a crear.
//
// TournamentSlug es opcional: si falta, la noticia es global.
type CreateInput struct {
	Title          string
	Slug           string
	Category       string
	Summary        string
	BodyMD         string
	TournamentSlug string
	AuthorUserID   string
	IsPinned       bool
	IsPublished    bool
}

// Create valida y persiste una noticia nueva.
//
// El slug se normaliza a partir del titulo cuando no se envia; la unicidad
// global la garantiza el indice UNIQUE de news_posts.slug.
func (s *Service) Create(ctx context.Context, in CreateInput) (domainnews.NewsPost, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return domainnews.NewsPost{}, domainnews.ErrEmptyTitle()
	}

	summary := strings.TrimSpace(in.Summary)
	if summary == "" {
		return domainnews.NewsPost{}, domainnews.ErrEmptySummary()
	}

	body := strings.TrimSpace(in.BodyMD)
	if body == "" {
		return domainnews.NewsPost{}, domainnews.ErrEmptyBody()
	}

	category, ok := domainnews.ParseCategory(strings.ToUpper(strings.TrimSpace(in.Category)))
	if !ok {
		return domainnews.NewsPost{}, domainnews.ErrInvalidCategory(in.Category)
	}

	slug := domainnews.NormalizeSlug(in.Slug)
	if slug == "" {
		slug = domainnews.NormalizeSlug(title)
	}
	if err := domainnews.ValidateSlug(slug); err != nil {
		return domainnews.NewsPost{}, err
	}

	// Comprobacion previa para dar un error claro. El indice UNIQUE sigue
	// siendo la garantia final (carrera entre dos admins) y su violacion
	// se traduce a Conflict en el adaptador postgres.
	if existing, err := s.repo.GetBySlug(ctx, slug); err == nil && existing.ID != "" {
		return domainnews.NewsPost{}, domainnews.ErrSlugTaken(slug)
	}

	post := domainnews.NewsPost{
		Title:       title,
		Slug:        slug,
		Category:    category,
		Summary:     summary,
		BodyMD:      body,
		IsPinned:    in.IsPinned,
		IsPublished: false,
	}

	if in.AuthorUserID != "" {
		author := in.AuthorUserID
		post.AuthorUserID = &author
	}

	tournamentSlug := strings.TrimSpace(in.TournamentSlug)
	if tournamentSlug != "" {
		id, err := s.repo.TournamentIDBySlug(ctx, tournamentSlug)
		if err != nil {
			return domainnews.NewsPost{}, err
		}
		post.TournamentID = &id
	}

	created, err := s.repo.Create(ctx, post)
	if err != nil {
		return domainnews.NewsPost{}, err
	}

	if in.IsPublished {
		return s.publish(ctx, created)
	}
	return created, nil
}

// GetByID devuelve la noticia indicada.
func (s *Service) GetByID(ctx context.Context, id string) (domainnews.NewsPost, error) {
	return s.repo.GetByID(ctx, id)
}

// notFoundOrNil convierte un error de repositorio en un AppError coherente.
func notFoundOrNil(err error) error {
	if err == nil {
		return nil
	}
	if ae := contract.AsAppError(err); ae.Code != contract.ErrInternal {
		return ae
	}
	return contract.Internal(err)
}

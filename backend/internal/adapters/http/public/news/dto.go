package news

import (
	"time"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
)

// CreateNewsRequest es el cuerpo de POST /api/v1/admin/news.
//
// tournamentSlug opcional: si no se envia, la noticia es global.
type CreateNewsRequest struct {
	TournamentSlug string `json:"tournamentSlug"`
	Title          string `json:"title"`
	Slug           string `json:"slug"`
	Category       string `json:"category"`
	Summary        string `json:"summary"`
	BodyMD         string `json:"bodyMd"`
	IsPinned       bool   `json:"isPinned"`
	IsPublished    bool   `json:"isPublished"`
}

// UpdateNewsRequest es el cuerpo de PATCH /api/v1/admin/news/:newsId.
//
// Todos los campos son opcionales: solo se aplican los enviados. Los
// punteros permiten distinguir "no enviado" de "false".
type UpdateNewsRequest struct {
	TournamentSlug *string `json:"tournamentSlug"`
	Title          *string `json:"title"`
	Category       *string `json:"category"`
	Summary        *string `json:"summary"`
	BodyMD         *string `json:"bodyMd"`
	IsPinned       *bool   `json:"isPinned"`
	IsPublished    *bool   `json:"isPublished"`
}

// NewsResponse es la representacion JSON de una noticia.
type NewsResponse struct {
	ID             string     `json:"id"`
	TournamentID   *string    `json:"tournamentId,omitempty"`
	AuthorUserID   *string    `json:"authorUserId,omitempty"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	Category       string     `json:"category"`
	Summary        string     `json:"summary"`
	BodyMD         string     `json:"bodyMd"`
	IsPinned       bool       `json:"isPinned"`
	IsPublished    bool       `json:"isPublished"`
	PublishedAtUTC *time.Time `json:"publishedAtUtc,omitempty"`
	CreatedAtUTC   time.Time  `json:"createdAtUtc"`
	UpdatedAtUTC   time.Time  `json:"updatedAtUtc"`
}

// toNewsResponse mapea la entidad de dominio al DTO de salida.
func toNewsResponse(post domainnews.NewsPost) NewsResponse {
	return NewsResponse{
		ID:             post.ID,
		TournamentID:   post.TournamentID,
		AuthorUserID:   post.AuthorUserID,
		Title:          post.Title,
		Slug:           post.Slug,
		Category:       post.Category.String(),
		Summary:        post.Summary,
		BodyMD:         post.BodyMD,
		IsPinned:       post.IsPinned,
		IsPublished:    post.IsPublished,
		PublishedAtUTC: post.PublishedAtUTC,
		CreatedAtUTC:   post.CreatedAtUTC,
		UpdatedAtUTC:   post.UpdatedAtUTC,
	}
}

package news

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
)

// pgxNoRows es el error que devuelve pgx cuando la consulta no trae filas.
var pgxNoRows = pgx.ErrNoRows

// newsScanner abstrae la lectura de una fila de news_posts.
type newsScanner interface {
	Scan(dest ...any) error
}

// scanNews mapea una fila de news_posts a la entidad de dominio.
//
// Las columnas nullable (tournament_id, author_user_id, published_at_utc)
// usan pgtype para distinguir NULL de un valor presente.
func scanNews(row newsScanner) (domainnews.NewsPost, error) {
	var (
		post           domainnews.NewsPost
		tournamentID   pgtype.UUID
		authorUserID   pgtype.UUID
		category       string
		publishedAtUTC pgtype.Timestamptz
	)

	err := row.Scan(
		&post.ID,
		&tournamentID,
		&authorUserID,
		&post.Title,
		&post.Slug,
		&category,
		&post.Summary,
		&post.BodyMD,
		&post.IsPinned,
		&post.IsPublished,
		&publishedAtUTC,
		&post.CreatedAtUTC,
		&post.UpdatedAtUTC,
	)
	if err != nil {
		return domainnews.NewsPost{}, err
	}

	post.TournamentID = uuidPtr(tournamentID)
	post.AuthorUserID = uuidPtr(authorUserID)

	cat, ok := domainnews.ParseCategory(category)
	if !ok {
		return domainnews.NewsPost{}, errors.New("news: categoria invalida en la base de datos: " + category)
	}
	post.Category = cat

	if publishedAtUTC.Valid {
		t := publishedAtUTC.Time.UTC()
		post.PublishedAtUTC = &t
	}

	return post, nil
}

// uuidPtr convierte un UUID nullable a puntero a string.
func uuidPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

// timePtr convierte un timestamptz nullable a puntero a time.Time.
func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

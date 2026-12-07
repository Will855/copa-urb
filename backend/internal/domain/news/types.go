// Package news modela los comunicados oficiales de la plataforma (Portal Home).
//
// Una noticia puede ser global (tournament_id nil) o estar ligada a un
// torneo concreto. El contenido es markdown y la categoria define la
// semantica editorial con la que el frontend la presenta.
package news

import "time"

// NewsPost es la entidad de un comunicado.
//
// El identificador y el autor son opcionales porque la tabla permite que se
// borren sin dejar huerfanos (ON DELETE SET NULL).
type NewsPost struct {
	ID           string
	TournamentID *string
	AuthorUserID *string
	Title        string
	Slug         string
	Category     Category
	Summary      string
	BodyMD       string
	IsPinned     bool
	IsPublished  bool
	// PublishedAtUTC es nil mientras la noticia es borrador.
	PublishedAtUTC *time.Time
	CreatedAtUTC   time.Time
	UpdatedAtUTC   time.Time
}

// IsGlobal indica si la noticia aplica a toda la plataforma.
func (p NewsPost) IsGlobal() bool { return p.TournamentID == nil }

// TournamentIDValue devuelve el id de torneo o cadena vacia si es global.
func (p NewsPost) TournamentIDValue() string {
	if p.TournamentID == nil {
		return ""
	}
	return *p.TournamentID
}

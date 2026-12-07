package standings

import (
	"context"

	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// TournamentBySlug devuelve la configuracion del torneo por su slug publico.
//
// Los criterios de desempate y el limite de amarillas para suspension son
// parte de la configuracion: se leen de la BD, nunca se asumen.
func (r *Repository) TournamentBySlug(ctx context.Context, slug string) (usecase.Tournament, error) {
	const sql = `
		SELECT id, slug, name, tiebreakers, yellow_cards_suspension
		FROM tournaments
		WHERE slug = $1`

	var t usecase.Tournament
	err := r.db(ctx).QueryRow(ctx, sql, slug).Scan(
		&t.ID,
		&t.Slug,
		&t.Name,
		&t.Tiebreakers,
		&t.YellowCardsSuspension,
	)
	if err != nil {
		if esNoRows(err) {
			return usecase.Tournament{}, notFound("torneo")
		}
		return usecase.Tournament{}, err
	}
	return t, nil
}

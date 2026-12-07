package news

import (
	"context"
	"fmt"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// ActiveTournaments devuelve los torneos OPEN o IN_PROGRESS.
//
// registered_teams cuenta los equipos inscribed y first_match_at_utc la
// fecha del primer partido programado: ambos datos alimentan las tarjetas
// "4/8 equipos" e "Inicia 17:00" del wireframe del Home.
func (r *HomeRepository) ActiveTournaments(ctx context.Context, limit int) ([]public.ActiveTournament, error) {
	const q = `SELECT
			t.id, t.slug, t.name, t.status, t.max_teams,
			t.registration_deadline_utc,
			(SELECT COUNT(*) FROM teams tm WHERE tm.tournament_id = t.id),
			(SELECT MIN(m.scheduled_at_utc) FROM matches m WHERE m.tournament_id = t.id)
		FROM tournaments t
		WHERE t.status IN ('OPEN', 'IN_PROGRESS')
		ORDER BY CASE t.status WHEN 'IN_PROGRESS' THEN 0 ELSE 1 END,
			t.registration_deadline_utc ASC
		LIMIT $1`

	rows, err := r.q(ctx).Query(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("news: no se pudieron leer los torneos activos: %w", err)
	}
	defer rows.Close()

	out := make([]public.ActiveTournament, 0, limit)
	for rows.Next() {
		var (
			t          public.ActiveTournament
			firstMatch *time.Time
		)
		err := rows.Scan(
			&t.ID, &t.Slug, &t.Name, &t.Status, &t.MaxTeams,
			&t.RegistrationDeadlineUTC,
			&t.RegisteredTeams,
			&firstMatch,
		)
		if err != nil {
			return nil, fmt.Errorf("news: no se pudo mapear el torneo activo: %w", err)
		}
		t.FirstMatchAtUTC = firstMatch
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("news: error al iterar los torneos activos: %w", err)
	}
	return out, nil
}

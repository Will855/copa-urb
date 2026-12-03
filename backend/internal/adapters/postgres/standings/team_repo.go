package standings

import (
	"context"

	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// Teams devuelve los equipos del torneo.
//
// Se leverage el indice idx_teams_tournament. El orden por nombre hace que
// la tabla sea reproducible incluso antes de aplicar los desempates.
func (r *Repository) Teams(ctx context.Context, tournamentID string) ([]usecase.Team, error) {
	const sql = `
		SELECT id, name
		FROM teams
		WHERE tournament_id = $1
		ORDER BY name`

	rows, err := r.db(ctx).Query(ctx, sql, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := make([]usecase.Team, 0, 16)
	for rows.Next() {
		var tm usecase.Team
		if err := rows.Scan(&tm.ID, &tm.Name); err != nil {
			return nil, err
		}
		teams = append(teams, tm)
	}
	return teams, rows.Err()
}

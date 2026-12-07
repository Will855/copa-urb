package standings

import (
	"context"

	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// Players devuelve la plantilla del torneo con sus flags de arquero y
// capitan.
//
// El filtro por equipo y por texto libre se aplica en memoria (el volumen es
// de cientos de filas), de modo que la cache de la vista completa sirve para
// todas las combinaciones de filtros.
func (r *Repository) Players(ctx context.Context, tournamentID string) ([]usecase.Player, error) {
	const sql = `
		SELECT id, team_id, full_name, jersey_number, is_goalkeeper, is_captain
		FROM players
		WHERE tournament_id = $1
		ORDER BY full_name`

	rows, err := r.db(ctx).Query(ctx, sql, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := make([]usecase.Player, 0, 128)
	for rows.Next() {
		var p usecase.Player
		if err := rows.Scan(
			&p.ID,
			&p.TeamID,
			&p.FullName,
			&p.JerseyNumber,
			&p.IsGoalkeeper,
			&p.IsCaptain,
		); err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, rows.Err()
}

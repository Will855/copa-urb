package standings

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// Matches devuelve los partidos que generan tabla.
//
// Solo se traen los LIVE y FINISHED: un partido SCHEDULED todavia no se ha
// disputado y contarlo falsearia PJ y resultados.
//
// Se apoya en idx_matches_tournament_schedule.
func (r *Repository) Matches(ctx context.Context, tournamentID string) ([]usecase.Match, error) {
	const sql = `
		SELECT id, home_team_id, away_team_id, home_score, away_score, status,
		       scheduled_at_utc, mvp_player_id
		FROM matches
		WHERE tournament_id = $1
		  AND status IN ('LIVE', 'FINISHED')
		ORDER BY scheduled_at_utc`

	rows, err := r.db(ctx).Query(ctx, sql, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]usecase.Match, 0, 32)
	for rows.Next() {
		var (
			m           usecase.Match
			mvpPlayerID pgtype.UUID
		)
		if err := rows.Scan(
			&m.ID,
			&m.HomeTeamID,
			&m.AwayTeamID,
			&m.HomeScore,
			&m.AwayScore,
			&m.Status,
			&m.ScheduledAt,
			&mvpPlayerID,
		); err != nil {
			return nil, err
		}
		if mvpPlayerID.Valid {
			m.MVPPlayerID = mvpPlayerID.String()
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}

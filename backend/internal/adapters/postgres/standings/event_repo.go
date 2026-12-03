package standings

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// MatchEvents devuelve los eventos de mesa que alimentan las estadisticas.
//
// Los eventos anulados (voided_at_utc IS NULL es FALSO) se excluyen: un
// evento anulado por la mesa tecnica ya no computa tarjetas ni fair play.
//
// El team_id del evento puede venir vacio (por ejemplo en una falta sin
// jugador): se completa con el equipo del jugador cuando existe.
//
// Se apoya en idx_match_events_tournament_stats.
func (r *Repository) MatchEvents(ctx context.Context, tournamentID string) ([]usecase.MatchEvent, error) {
	const sql = `
		SELECT me.id, me.match_id, me.event_type,
		       COALESCE(me.team_id, p.team_id), me.player_id, me.voided_at_utc
		FROM match_events me
		LEFT JOIN players p
		       ON p.id = me.player_id AND p.tournament_id = me.tournament_id
		WHERE me.tournament_id = $1
		  AND me.voided_at_utc IS NULL
		ORDER BY me.occurred_at_utc`

	rows, err := r.db(ctx).Query(ctx, sql, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]usecase.MatchEvent, 0, 64)
	for rows.Next() {
		var (
			e           usecase.MatchEvent
			teamID      pgtype.UUID
			playerID    pgtype.UUID
			voidedAtUTC pgtype.Timestamptz
		)
		if err := rows.Scan(
			&e.ID,
			&e.MatchID,
			&e.Type,
			&teamID,
			&playerID,
			&voidedAtUTC,
		); err != nil {
			return nil, err
		}
		if teamID.Valid {
			e.TeamID = teamID.String()
		}
		if playerID.Valid {
			e.PlayerID = playerID.String()
		}
		if voidedAtUTC.Valid {
			t := voidedAtUTC.Time.UTC()
			e.VoidedAtUTC = &t
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

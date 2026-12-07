package standings

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// PlayerEvents devuelve los eventos de mesa de un jugador del torneo.
//
// A diferencia de MatchEvents, aqui NO se filtran los anulados: el reporte
// de la ficha muestra el rastro del "deshacer". El alcance por
// tournament_id evita que un jugador de otro torneo se lea por accidente.
//
// El indice idx_match_events_tournament_stats resuelve el filtro por
// tournament_id; el volumen por torneo es de cientos de filas.
func (r *Repository) PlayerEvents(ctx context.Context, tournamentID, playerID string) ([]usecase.PlayerEvent, error) {
	player, err := parseUUID(playerID)
	if err != nil {
		return nil, err
	}

	const sql = `
		SELECT me.id, me.match_id, me.player_id, me.event_type,
		       me.period, me.match_minute, me.elapsed_ms_in_period, me.voided_at_utc
		FROM match_events me
		WHERE me.tournament_id = $1
		  AND me.player_id = $2
		ORDER BY me.occurred_at_utc`

	rows, err := r.db(ctx).Query(ctx, sql, tournamentID, player)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]usecase.PlayerEvent, 0, 16)
	for rows.Next() {
		var (
			e           usecase.PlayerEvent
			voidedAtUTC pgtype.Timestamptz
		)
		if err := rows.Scan(
			&e.ID,
			&e.MatchID,
			&e.PlayerID,
			&e.Type,
			&e.Period,
			&e.MatchMinute,
			&e.ElapsedMSInPeriod,
			&voidedAtUTC,
		); err != nil {
			return nil, err
		}
		if voidedAtUTC.Valid {
			t := voidedAtUTC.Time.UTC()
			e.VoidedAtUTC = &t
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// parseUUID convierte un identificador de texto a UUID de Postgres.
//
// Un identificador invalido se traduce a "no encontrado": la ruta no debe
// revelar el formato interno de los ids ni devolver un 500.
func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, contract.NotFound("recurso no encontrado")
	}
	return id, nil
}

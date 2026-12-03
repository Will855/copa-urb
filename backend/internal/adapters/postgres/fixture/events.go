package fixture

import (
	"context"
	"encoding/json"
	"errors"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// errTeamNotFound se propaga al caso de uso para que lo traduzca a 404.
var errTeamNotFound = uc.ErrTeamNotFound

// nullableUUID convierte un UUID opcional en un valor pgx, de modo que NULL
// se distinga de la cadena vacia.
func nullableUUID(id *string) pgtype.UUID {
	if id == nil || *id == "" {
		return pgtype.UUID{}
	}
	var u pgtype.UUID
	if err := u.Scan(*id); err != nil {
		return pgtype.UUID{}
	}
	return u
}

// isNoRows indica si el error es "no rows" de pgx.
func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// AppendEvent registra un evento en la linea de tiempo del partido.
//
// El identificador lo genera la base (gen_random_uuid) y se devuelve para
// poder referenciarlo en la respuesta.
func (r *Repo) AppendEvent(ctx context.Context, ev domain.MatchEvent) (string, error) {
	const q = `INSERT INTO match_events (
		tournament_id, match_id, event_type, team_id, player_id,
		period, match_minute, elapsed_ms_in_period,
		metadata, recorded_by_user_id, device_id, occurred_at_utc
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10, $11, $12)
	RETURNING id`

	metadata, err := json.Marshal(ev.Metadata)
	if err != nil {
		return "", err
	}

	var id string
	err = r.Querier(ctx).QueryRow(ctx, q,
		ev.TournamentID, ev.MatchID, ev.EventType,
		nullableUUID(ev.TeamID), nullableUUID(ev.PlayerID),
		ev.Period, ev.MatchMinute, ev.ElapsedMSInPeriod,
		string(metadata), nullableUUID(ev.RecordedByUserID), ev.DeviceID, ev.OccurredAtUTC,
	).Scan(&id)
	if err != nil {
		return "", translateError(err)
	}
	return id, nil
}

// ListMatchEvents devuelve la linea de tiempo de eventos de un partido.
//
// Los eventos anulados (voided_at_utc) se conservan en el historico, pero se
// marcan para que el consumidor pueda distinguirlos.
func (r *Repo) ListMatchEvents(ctx context.Context, matchID string) ([]domain.MatchEvent, error) {
	const q = `SELECT id, tournament_id, match_id, event_type, team_id, player_id,
		period, match_minute, elapsed_ms_in_period,
		metadata, recorded_by_user_id, device_id, occurred_at_utc, voided_at_utc
		FROM match_events WHERE match_id = $1 ORDER BY occurred_at_utc ASC, id ASC`

	rows, err := r.Querier(ctx).Query(ctx, q, matchID)
	if err != nil {
		return nil, translateError(err)
	}
	defer rows.Close()

	out := make([]domain.MatchEvent, 0, 16)
	for rows.Next() {
		var ev domain.MatchEvent
		var teamID pgtype.Text
		var playerID pgtype.Text
		var recordedBy pgtype.Text
		var deviceID pgtype.Text
		var voidedAt pgtype.Timestamptz
		var metadata []byte

		if err := rows.Scan(
			&ev.ID, &ev.TournamentID, &ev.MatchID, &ev.EventType, &teamID, &playerID,
			&ev.Period, &ev.MatchMinute, &ev.ElapsedMSInPeriod,
			&metadata, &recordedBy, &deviceID, &ev.OccurredAtUTC, &voidedAt,
		); err != nil {
			return nil, translateError(err)
		}

		if teamID.Valid {
			v := teamID.String
			ev.TeamID = &v
		}
		if playerID.Valid {
			v := playerID.String
			ev.PlayerID = &v
		}
		if recordedBy.Valid {
			v := recordedBy.String
			ev.RecordedByUserID = &v
		}
		if deviceID.Valid {
			v := deviceID.String
			ev.DeviceID = &v
		}
		if voidedAt.Valid {
			t := voidedAt.Time
			ev.VoidedAtUTC = &t
		}
		if len(metadata) > 0 {
			_ = json.Unmarshal(metadata, &ev.Metadata)
		}
		out = append(out, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, translateError(err)
	}
	return out, nil
}

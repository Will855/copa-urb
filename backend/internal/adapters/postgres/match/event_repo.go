package match

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// InsertEvent inserta un evento del acta.
//
// Los metadatos se guardan como jsonb: son datos libres (por ejemplo, el
// estado disciplinario) que el modulo de estadisticas puede leer.
func (r *Repository) InsertEvent(ctx context.Context, ev match.MatchEvent) (match.MatchEvent, error) {
	matchID, err := parseUUID(ev.MatchID)
	if err != nil {
		return match.MatchEvent{}, err
	}
	tournamentID, err := parseUUID(ev.TournamentID)
	if err != nil {
		return match.MatchEvent{}, err
	}
	teamID, err := nullableUUID(ev.TeamID)
	if err != nil {
		return match.MatchEvent{}, wrapDB("team id invalido", err)
	}
	playerID, err := nullableUUID(ev.PlayerID)
	if err != nil {
		return match.MatchEvent{}, wrapDB("player id invalido", err)
	}
	mutationID, err := nullableUUID(ev.ClientMutationID)
	if err != nil {
		return match.MatchEvent{}, wrapDB("client mutation id invalido", err)
	}
	userID, err := nullableUUID(ev.RecordedByUserID)
	if err != nil {
		return match.MatchEvent{}, wrapDB("recorded by user id invalido", err)
	}

	metadata, err := marshalMetadata(ev.Metadata)
	if err != nil {
		return match.MatchEvent{}, err
	}

	row := r.q(ctx).QueryRow(ctx, `
		INSERT INTO match_events (
			tournament_id, match_id, event_type, team_id, player_id,
			period, match_minute, elapsed_ms_in_period, metadata,
			client_mutation_id, recorded_by_user_id, device_id, occurred_at_utc
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id::text, occurred_at_utc`,
		tournamentID,
		matchID,
		string(ev.Type),
		teamID,
		playerID,
		ev.Period,
		ev.MatchMinute,
		ev.ElapsedMSInPeriod,
		metadata,
		mutationID,
		userID,
		nullableText(ev.DeviceID),
		ev.OccurredAtUTC.UTC(),
	)
	if err != nil {
		// La violacion de unicidad del client_mutation_id significa que la
		// mutacion ya se aplico: es idempotencia, no un error.
		if isUniqueViolation(err) {
			return ev, nil
		}
		return match.MatchEvent{}, wrapDB("no se pudo insertar el evento", err)
	}
	if err := row.Scan(&ev.ID, &ev.OccurredAtUTC); err != nil {
		return match.MatchEvent{}, wrapDB("no se pudo leer el evento insertado", err)
	}
	return ev, nil
}

// EventByID lee un evento del acta.
func (r *Repository) EventByID(ctx context.Context, eventID string) (*match.MatchEvent, error) {
	id, err := parseUUID(eventID)
	if err != nil {
		return nil, err
	}
	row := r.q(ctx).QueryRow(ctx,
		`SELECT `+eventColumns+` FROM match_events WHERE id = $1`, id)
	ev, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, contract.NotFound("evento no encontrado")
		}
		return nil, wrapDB("no se pudo leer el evento", err)
	}
	return ev, nil
}

// VoidEvent anula logicamente un evento.
//
// No se borra nada: el rastro se conserva y voided_at_utc marca la anulacion.
func (r *Repository) VoidEvent(ctx context.Context, eventID, userID string, now time.Time) error {
	id, err := parseUUID(eventID)
	if err != nil {
		return err
	}
	by, err := nullableUUID(userID)
	if err != nil {
		return wrapDB("voided by user id invalido", err)
	}
	_, err = r.q(ctx).Exec(ctx, `
		UPDATE match_events
		SET voided_at_utc = $2, voided_by_user_id = $3
		WHERE id = $1 AND voided_at_utc IS NULL`,
		id, now.UTC(), by)
	if err != nil {
		return wrapDB("no se pudo anular el evento", err)
	}
	return nil
}

// PlayerCards cuenta las tarjetas no anuladas de un jugador en el partido.
func (r *Repository) PlayerCards(ctx context.Context, matchID, playerID string) (int, int, error) {
	matchUUID, err := parseUUID(matchID)
	if err != nil {
		return 0, 0, err
	}
	playerUUID, err := parseUUID(playerID)
	if err != nil {
		return 0, 0, err
	}
	var yellows, reds int64
	err = r.q(ctx).QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE event_type = 'YELLOW'),
			COUNT(*) FILTER (WHERE event_type = 'RED')
		FROM match_events
		WHERE match_id = $1 AND player_id = $2 AND voided_at_utc IS NULL`,
		matchUUID, playerUUID).Scan(&yellows, &reds)
	if err != nil {
		return 0, 0, wrapDB("no se pudieron contar las tarjetas", err)
	}
	return int(yellows), int(reds), nil
}

// TeamOfPlayer resuelve el equipo de un jugador del torneo.
func (r *Repository) TeamOfPlayer(ctx context.Context, tournamentID, playerID string) (string, error) {
	tournamentUUID, err := parseUUID(tournamentID)
	if err != nil {
		return "", err
	}
	playerUUID, err := parseUUID(playerID)
	if err != nil {
		return "", err
	}
	var teamID string
	err = r.q(ctx).QueryRow(ctx,
		`SELECT team_id::text FROM players WHERE id = $1 AND tournament_id = $2`,
		playerUUID, tournamentUUID).Scan(&teamID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", contract.NotFound("jugador no encontrado")
		}
		return "", wrapDB("no se pudo resolver el equipo del jugador", err)
	}
	return teamID, nil
}

// marshalMetadata serializa los metadatos del evento a jsonb.
func marshalMetadata(metadata map[string]any) ([]byte, error) {
	if metadata == nil {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(metadata)
	if err != nil {
		return nil, wrapDB("no se pudo serializar los metadatos", err)
	}
	return b, nil
}

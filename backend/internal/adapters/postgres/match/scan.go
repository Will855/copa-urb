package match

import (
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
)

// matchColumns son las columnas del partido que lee el repositorio.
//
// Los uuid se castean a texto para no arrastrar el tipo nativo de Postgres
// al dominio; los null se convierten en cadena vacia.
const matchColumns = `id::text, tournament_id::text, phase, status,
	home_team_id::text, away_team_id::text,
	home_score, away_score,
	home_fouls_period, away_fouls_period,
	home_timeouts_period, away_timeouts_period,
	COALESCE(mvp_player_id::text, ''),
	clock_period, clock_is_running, clock_started_at_utc, clock_accumulated_ms,
	state_version,
	COALESCE(clock_operator_device_id, ''),
	COALESCE(events_operator_device_id, '')`

// scanMatch mapea una fila de matches a la entidad de dominio.
func scanMatch(row pgx.Row) (*match.Match, error) {
	var m match.Match
	var status string
	var started pgtype.Timestamptz

	err := row.Scan(
		&m.ID, &m.TournamentID, &m.Phase, &status,
		&m.HomeTeamID, &m.AwayTeamID,
		&m.HomeScore, &m.AwayScore,
		&m.HomeFoulsPeriod, &m.AwayFoulsPeriod,
		&m.HomeTimeoutsPeriod, &m.AwayTimeoutsPeriod,
		&m.MVPPlayerID,
		&m.Clock.Period, &m.Clock.IsRunning, &started, &m.Clock.AccumulatedMS,
		&m.StateVersion,
		&m.ClockOperatorDeviceID, &m.EventsOperatorDeviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("match: no se pudo mapear la fila del partido: %w", err)
	}

	m.Status = match.Status(status)
	if started.Valid {
		t := started.Time.UTC()
		m.Clock.StartedAtUTC = &t
	}
	return &m, nil
}

// scanEvent mapea una fila de match_events a la entidad de dominio.
func scanEvent(row pgx.Row) (*match.MatchEvent, error) {
	var ev match.MatchEvent
	var eventType string
	var voided pgtype.Timestamptz

	err := row.Scan(
		&ev.ID, &ev.TournamentID, &ev.MatchID, &eventType,
		&ev.TeamID, &ev.PlayerID,
		&ev.Period, &ev.MatchMinute, &ev.ElapsedMSInPeriod,
		&ev.Metadata,
		&ev.ClientMutationID, &ev.DeviceID,
		&ev.OccurredAtUTC, &voided,
	)
	if err != nil {
		return nil, fmt.Errorf("match: no se pudo mapear la fila del evento: %w", err)
	}

	ev.Type = match.EventType(eventType)
	if voided.Valid {
		t := voided.Time.UTC()
		ev.VoidedAtUTC = &t
	}
	return &ev, nil
}

// eventColumns son las columnas de match_events que lee el repositorio.
const eventColumns = `id::text, tournament_id::text, match_id::text, event_type,
	COALESCE(team_id::text, ''), COALESCE(player_id::text, ''),
	period, match_minute, elapsed_ms_in_period,
	metadata,
	COALESCE(client_mutation_id::text, ''), COALESCE(device_id, ''),
	occurred_at_utc, voided_at_utc`

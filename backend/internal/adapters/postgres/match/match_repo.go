package match

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// MatchByID lee el partido sin bloquear la fila.
func (r *Repository) MatchByID(ctx context.Context, matchID string) (*match.Match, error) {
	id, err := parseUUID(matchID)
	if err != nil {
		return nil, err
	}
	row := r.q(ctx).QueryRow(ctx,
		`SELECT `+matchColumns+` FROM matches WHERE id = $1`, id)
	m, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, contract.NotFound("partido no encontrado")
		}
		return nil, wrapDB("no se pudo leer el partido", err)
	}
	return m, nil
}

// LockMatch lee el partido con bloqueo pesimista (SELECT ... FOR UPDATE).
//
// El bloqueo serializa a los dos operadores de mesa: el Operador 2 espera a
// que el Operador 1 termine su comando antes de aplicar el suyo.
func (r *Repository) LockMatch(ctx context.Context, matchID string) (*match.Match, error) {
	id, err := parseUUID(matchID)
	if err != nil {
		return nil, err
	}
	row := r.q(ctx).QueryRow(ctx,
		`SELECT `+matchColumns+` FROM matches WHERE id = $1 FOR UPDATE`, id)
	m, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, contract.NotFound("partido no encontrado")
		}
		return nil, wrapDB("no se pudo bloquear el partido", err)
	}
	return m, nil
}

// SaveMatch persiste el estado completo del partido.
//
// El UPDATE es una sola sentencia: marcador, contadores del periodo, reloj y
// state_version se mueven de forma atomica.
func (r *Repository) SaveMatch(ctx context.Context, m *match.Match) error {
	id, err := parseUUID(m.ID)
	if err != nil {
		return err
	}
	mvp, err := nullableUUID(m.MVPPlayerID)
	if err != nil {
		return err
	}
	started, err := nullableTime(m.Clock.StartedAtUTC)
	if err != nil {
		return err
	}

	_, err = r.q(ctx).Exec(ctx, `
		UPDATE matches SET
			status = $2,
			home_score = $3,
			away_score = $4,
			home_fouls_period = $5,
			away_fouls_period = $6,
			home_timeouts_period = $7,
			away_timeouts_period = $8,
			mvp_player_id = $9,
			clock_period = $10,
			clock_is_running = $11,
			clock_started_at_utc = $12,
			clock_accumulated_ms = $13,
			state_version = $14,
			clock_operator_device_id = $15,
			events_operator_device_id = $16,
			updated_at_utc = now()
		WHERE id = $1`,
		id,
		string(m.Status),
		m.HomeScore,
		m.AwayScore,
		m.HomeFoulsPeriod,
		m.AwayFoulsPeriod,
		m.HomeTimeoutsPeriod,
		m.AwayTimeoutsPeriod,
		mvp,
		m.Clock.Period,
		m.Clock.IsRunning,
		started,
		m.Clock.AccumulatedMS,
		m.StateVersion,
		nullableText(m.ClockOperatorDeviceID),
		nullableText(m.EventsOperatorDeviceID),
	)
	if err != nil {
		return wrapDB("no se pudo guardar el partido", err)
	}
	return nil
}

// ClaimRole registra el dispositivo que reclama un rol de mesa.
//
// Si el dispositivo tenia el otro rol, lo libera: una tablet no puede
// operar los dos roles a la vez.
func (r *Repository) ClaimRole(ctx context.Context, matchID string, role contract.OperatorRole, deviceID string, now time.Time) (*match.Match, error) {
	id, err := parseUUID(matchID)
	if err != nil {
		return nil, err
	}
	row := r.q(ctx).QueryRow(ctx, `
		UPDATE matches SET
			clock_operator_device_id = CASE
				WHEN $2 = 'CLOCK' THEN $3
				WHEN clock_operator_device_id = $3 THEN NULL
				ELSE clock_operator_device_id
			END,
			clock_operator_claimed_at = CASE
				WHEN $2 = 'CLOCK' THEN $4
				WHEN clock_operator_device_id = $3 THEN NULL
				ELSE clock_operator_claimed_at
			END,
			events_operator_device_id = CASE
				WHEN $2 = 'EVENTS' THEN $3
				WHEN events_operator_device_id = $3 THEN NULL
				ELSE events_operator_device_id
			END,
			events_operator_claimed_at = CASE
				WHEN $2 = 'EVENTS' THEN $4
				WHEN events_operator_device_id = $3 THEN NULL
				ELSE events_operator_claimed_at
			END,
			updated_at_utc = now()
		WHERE id = $1
		RETURNING `+matchColumns,
		id, string(role), deviceID, now.UTC())
	m, err := scanMatch(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, contract.NotFound("partido no encontrado")
		}
		return nil, wrapDB("no se pudo reclamar el rol de mesa", err)
	}
	return m, nil
}

package fixture

import (
	"context"
	"fmt"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/jackc/pgx/v5/pgtype"
)

// matchColumns es la lista de columnas del SELECT de partidos.
//
// Se mantiene centralizada para que el scan y los INSERT no se desincronicen.
const matchColumns = `id, tournament_id, phase, scheduled_at_utc, status,
	home_team_id, away_team_id, home_score, away_score,
	home_fouls_period, away_fouls_period,
	home_timeouts_period, away_timeouts_period,
	mvp_player_id, clock_period, clock_is_running, clock_started_at_utc,
	clock_accumulated_ms, state_version,
	clock_operator_device_id, events_operator_device_id,
	created_at_utc, updated_at_utc`

// InsertMatch inserta un partido y devuelve su identificador.
func (r *Repo) InsertMatch(ctx context.Context, m domain.Match) (string, error) {
	const q = `INSERT INTO matches (
		tournament_id, phase, scheduled_at_utc, status,
		home_team_id, away_team_id,
		home_score, away_score,
		home_fouls_period, away_fouls_period,
		home_timeouts_period, away_timeouts_period,
		clock_period, clock_is_running, clock_started_at_utc,
		clock_accumulated_ms, state_version,
		created_at_utc, updated_at_utc
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
	) RETURNING id`

	var id string
	err := r.Querier(ctx).QueryRow(ctx, q,
		m.TournamentID, m.Phase, m.ScheduledAtUTC, string(m.Status),
		m.HomeTeamID, m.AwayTeamID,
		m.HomeScore, m.AwayScore,
		m.HomeFoulsPeriod, m.AwayFoulsPeriod,
		m.HomeTimeoutsPeriod, m.AwayTimeoutsPeriod,
		m.ClockPeriod, m.ClockIsRunning, nullableTimestamptz(m.ClockStartedAtUTC),
		m.ClockAccumulatedMS, m.StateVersion,
		m.CreatedAtUTC, m.UpdatedAtUTC,
	).Scan(&id)
	if err != nil {
		return "", translateError(err)
	}
	return id, nil
}

// InsertMatches inserta varios partidos usando la querier activa.
//
// Se ejecuta dentro de la transaccion abierta por el caso de uso: si una
// insercion falla, la transaccion entera se revierte (todo o nada).
func (r *Repo) InsertMatches(ctx context.Context, ms []domain.Match) ([]string, error) {
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		id, err := r.InsertMatch(ctx, m)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// GetMatch devuelve un partido por identificador.
func (r *Repo) GetMatch(ctx context.Context, matchID string) (domain.Match, error) {
	q := `SELECT ` + matchColumns + ` FROM matches WHERE id = $1`
	m, err := scanMatch(r.Querier(ctx).QueryRow(ctx, q, matchID))
	if err != nil {
		return domain.Match{}, translateError(err)
	}
	return m, nil
}

// GetMatchForUpdate devuelve un partido bloqueando la fila.
//
// El bloqueo pesimista evita que el override administrativo y un comando de
// la mesa tecnica se pisen sobre la misma fila.
func (r *Repo) GetMatchForUpdate(ctx context.Context, matchID string) (domain.Match, error) {
	q := `SELECT ` + matchColumns + ` FROM matches WHERE id = $1 FOR UPDATE`
	m, err := scanMatch(r.Querier(ctx).QueryRow(ctx, q, matchID))
	if err != nil {
		return domain.Match{}, translateError(err)
	}
	return m, nil
}

// UpdateMatch persiste los cambios del acta (marcador, estado y reloj).
func (r *Repo) UpdateMatch(ctx context.Context, m domain.Match) error {
	const q = `UPDATE matches SET
		status = $2,
		home_score = $3, away_score = $4,
		clock_period = $5, clock_is_running = $6, clock_started_at_utc = $7,
		clock_accumulated_ms = $8,
		state_version = $9,
		updated_at_utc = $10
	WHERE id = $1`

	_, err := r.Querier(ctx).Exec(ctx, q,
		m.ID, string(m.Status),
		m.HomeScore, m.AwayScore,
		m.ClockPeriod, m.ClockIsRunning, nullableTimestamptz(m.ClockStartedAtUTC),
		m.ClockAccumulatedMS,
		m.StateVersion,
		m.UpdatedAtUTC,
	)
	if err != nil {
		return translateError(err)
	}
	return nil
}

// ListMatches devuelve el calendario de un torneo con filtros opcionales.
//
// Los filtros se construyen siempre con parametros ($1, $2...); la unica
// concatenacion posible es sobre fragmentos SQL fijos de la propia consulta.
func (r *Repo) ListMatches(ctx context.Context, q uc.MatchQuery) ([]domain.Match, error) {
	sql := `SELECT ` + matchColumns + ` FROM matches WHERE tournament_id = $1`
	args := []any{q.TournamentID}

	if q.Status != "" {
		args = append(args, q.Status)
		sql += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if q.From != nil {
		args = append(args, *q.From)
		sql += fmt.Sprintf(" AND scheduled_at_utc >= $%d", len(args))
	}
	if q.To != nil {
		args = append(args, *q.To)
		sql += fmt.Sprintf(" AND scheduled_at_utc <= $%d", len(args))
	}
	sql += " ORDER BY scheduled_at_utc ASC, phase ASC"

	limit := q.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	args = append(args, limit)
	sql += fmt.Sprintf(" LIMIT $%d", len(args))
	if q.Offset > 0 {
		args = append(args, q.Offset)
		sql += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.Querier(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, translateError(err)
	}
	defer rows.Close()

	out := make([]domain.Match, 0, 16)
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, translateError(err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, translateError(err)
	}
	return out, nil
}

// ListExistingPairs devuelve los pares local/visitante ya usados en una fase.
func (r *Repo) ListExistingPairs(ctx context.Context, tournamentID, phase string) ([]domain.Pair, error) {
	const q = `SELECT home_team_id, away_team_id FROM matches
		WHERE tournament_id = $1 AND phase = $2`

	rows, err := r.Querier(ctx).Query(ctx, q, tournamentID, phase)
	if err != nil {
		return nil, translateError(err)
	}
	defer rows.Close()

	out := make([]domain.Pair, 0, 16)
	for rows.Next() {
		var p domain.Pair
		if err := rows.Scan(&p.HomeTeamID, &p.AwayTeamID); err != nil {
			return nil, translateError(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, translateError(err)
	}
	return out, nil
}

// ListTournamentTeamIDs devuelve los equipos inscritos en un torneo.
func (r *Repo) ListTournamentTeamIDs(ctx context.Context, tournamentID string) ([]string, error) {
	const q = `SELECT id FROM teams WHERE tournament_id = $1 ORDER BY created_at_utc ASC, id ASC`

	rows, err := r.Querier(ctx).Query(ctx, q, tournamentID)
	if err != nil {
		return nil, translateError(err)
	}
	defer rows.Close()

	out := make([]string, 0, 8)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, translateError(err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, translateError(err)
	}
	return out, nil
}

// TeamTournamentID devuelve el torneo al que pertenece un equipo.
func (r *Repo) TeamTournamentID(ctx context.Context, teamID string) (string, error) {
	const q = `SELECT tournament_id FROM teams WHERE id = $1`

	var tournamentID string
	err := r.Querier(ctx).QueryRow(ctx, q, teamID).Scan(&tournamentID)
	if err != nil {
		if isNoRows(err) {
			return "", errTeamNotFound
		}
		return "", translateError(err)
	}
	return tournamentID, nil
}

// scanMatch mapea una fila de `matches` a la entidad de dominio.
//
// Los campos nullable se usan con pgtype para distinguir NULL de su valor
// cero sin depender de punteros a punteros.
func scanMatch(row rowScanner) (domain.Match, error) {
	var m domain.Match
	var status string
	var mvp pgtype.Text
	var clockStarted pgtype.Timestamptz
	var clockDevice pgtype.Text
	var eventsDevice pgtype.Text

	err := row.Scan(
		&m.ID, &m.TournamentID, &m.Phase, &m.ScheduledAtUTC, &status,
		&m.HomeTeamID, &m.AwayTeamID,
		&m.HomeScore, &m.AwayScore,
		&m.HomeFoulsPeriod, &m.AwayFoulsPeriod,
		&m.HomeTimeoutsPeriod, &m.AwayTimeoutsPeriod,
		&mvp, &m.ClockPeriod, &m.ClockIsRunning, &clockStarted,
		&m.ClockAccumulatedMS, &m.StateVersion,
		&clockDevice, &eventsDevice,
		&m.CreatedAtUTC, &m.UpdatedAtUTC,
	)
	if err != nil {
		return domain.Match{}, err
	}

	m.Status = domain.Status(status)
	if mvp.Valid {
		v := mvp.String
		m.MVPPlayerID = &v
	}
	if clockStarted.Valid {
		t := clockStarted.Time
		m.ClockStartedAtUTC = &t
	}
	if clockDevice.Valid {
		v := clockDevice.String
		m.ClockOperatorDeviceID = &v
	}
	if eventsDevice.Valid {
		v := eventsDevice.String
		m.EventsOperatorDeviceID = &v
	}
	return m, nil
}

// nullableTimestamptz convierte un instante opcional en un valor pgx,
// de modo que NULL se distinga de la epoca Unix.
func nullableTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

// rowScanner abstrae pgx.Row y pgx.Rows para el scan de partidos.
type rowScanner interface {
	Scan(dest ...any) error
}

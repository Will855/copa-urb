package news

import (
	"context"
	"fmt"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// HomeRepository es el adaptador PostgreSQL del agregado de portada.
//
// Implementa public.Repository (internal/usecase/public). La tabla matches
// es legible por todos los modulos: aqui se consultan joins de tournament,
// teams y matches sin tocar los repositorios de otros modulos.
type HomeRepository struct {
	txm *postgres.TxManager
}

// NewHomeRepository crea el repositorio de lectura del Home.
func NewHomeRepository(txm *postgres.TxManager) *HomeRepository {
	return &HomeRepository{txm: txm}
}

// q devuelve la querier a usar: transaccion activa o pool.
func (r *HomeRepository) q(ctx context.Context) postgres.DBTX {
	return r.txm.Resolve(ctx)
}

// LiveMatches devuelve los partidos en curso de todos los torneos.
func (r *HomeRepository) LiveMatches(ctx context.Context, limit int) ([]public.LiveMatch, error) {
	const q = `SELECT
			m.id, m.tournament_id, t.slug, t.name, t.half_duration_minutes,
			m.home_score, m.away_score,
			m.clock_period, m.clock_is_running, m.clock_started_at_utc, m.clock_accumulated_ms,
			ht.id, ht.name, ht.urbanization, ht.color_hex,
			at.id, at.name, at.urbanization, at.color_hex
		FROM matches m
		JOIN tournaments t ON t.id = m.tournament_id
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.status = 'LIVE'
		ORDER BY m.clock_started_at_utc DESC NULLS LAST, m.scheduled_at_utc ASC
		LIMIT $1`

	rows, err := r.q(ctx).Query(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("news: no se pudieron leer los partidos en vivo: %w", err)
	}
	defer rows.Close()

	out := make([]public.LiveMatch, 0, limit)
	for rows.Next() {
		var (
			m           public.LiveMatch
			startedAt   *time.Time
		)
		err := rows.Scan(
			&m.MatchID, &m.TournamentID, &m.TournamentSlug, &m.TournamentName, &m.HalfDurationMinutes,
			&m.HomeScore, &m.AwayScore,
			&m.ClockPeriod, &m.ClockIsRunning, &startedAt, &m.ClockAccumulatedMS,
			&m.HomeTeam.ID, &m.HomeTeam.Name, &m.HomeTeam.Urbanization, &m.HomeTeam.ColorHex,
			&m.AwayTeam.ID, &m.AwayTeam.Name, &m.AwayTeam.Urbanization, &m.AwayTeam.ColorHex,
		)
		if err != nil {
			return nil, fmt.Errorf("news: no se pudo mapear el partido en vivo: %w", err)
		}
		m.ClockStartedAtUTC = startedAt
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("news: error al iterar los partidos en vivo: %w", err)
	}
	return out, nil
}

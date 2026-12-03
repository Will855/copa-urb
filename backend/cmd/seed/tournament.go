package main

import (
	"context"
	"fmt"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
)

// ensureTournament crea el torneo de desarrollo con reglas STOPPAGE.
//
// El plazo de inscripcion se fija a 30 dias vista para que el flujo de
// capitanes (plantilla) este abierto durante el desarrollo.
func ensureTournament(ctx context.Context, pool *postgres.Pool, adminID string) (string, error) {
	q := pool.Pool

	var existing string
	err := q.QueryRow(ctx, `SELECT id FROM tournaments WHERE slug = $1`, devTournamentSlug).Scan(&existing)
	if err == nil {
		return existing, nil
	}

	deadline := time.Now().UTC().Add(30 * 24 * time.Hour)

	var id string
	err = q.QueryRow(ctx, `
		INSERT INTO tournaments (
			slug, name, status, created_by_user_id,
			max_teams, min_players, max_players, registration_deadline_utc,
			half_duration_minutes, clock_type, timeouts_per_half,
			accumulated_fouls_limit, yellow_cards_suspension, red_card_penalty_minutes,
			tiebreakers
		) VALUES (
			$1, $2, 'IN_PROGRESS', $3,
			8, 5, 12, $4,
			15, 'STOPPAGE', 1,
			5, 2, 2,
			ARRAY['GOAL_DIFF', 'GOALS_FOR', 'HEAD_TO_HEAD', 'FAIR_PLAY']
		)
		RETURNING id
	`, devTournamentSlug, "Copa Inter-Urb 2026", adminID, deadline).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el torneo: %w", err)
	}
	return id, nil
}

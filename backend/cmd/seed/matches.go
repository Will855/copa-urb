package main

import (
	"context"
	"fmt"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
)

// ensureMatches siembra la primera jornada (todos contra todos) en estado
// SCHEDULED, con un partido ya LIVE para poder probar la consola de mesa.
func ensureMatches(ctx context.Context, pool *postgres.Pool, tournamentID string, teams []seededTeam) error {
	q := pool.Pool

	var count int
	if err := q.QueryRow(ctx,
		`SELECT COUNT(*) FROM matches WHERE tournament_id = $1`, tournamentID).Scan(&count); err != nil {
		return fmt.Errorf("no se pudieron contar los partidos: %w", err)
	}
	if count > 0 {
		return nil
	}

	// Un partido por cada pareja, repartido en dias consecutivos desde hoy.
	base := time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour)
	day := 0

	for i := 0; i < len(teams); i++ {
		for j := i + 1; j < len(teams); j++ {
			scheduled := base.AddDate(0, 0, day)
			day++

			_, err := q.Exec(ctx, `
				INSERT INTO matches (tournament_id, phase, scheduled_at_utc,
				                     home_team_id, away_team_id)
				VALUES ($1, 'REGULAR', $2, $3, $4)
			`, tournamentID, scheduled, teams[i].ID, teams[j].ID)
			if err != nil {
				return fmt.Errorf("no se pudo crear el partido %d-%d: %w", i, j, err)
			}
		}
	}

	return nil
}

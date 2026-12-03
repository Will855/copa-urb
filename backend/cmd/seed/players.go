package main

import (
	"context"
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
)

// devPlayerNames son los nombres de la plantilla de desarrollo. El primer
// nombre de cada equipo es su capitan.
var devPlayerNames = []string{
	"Capitan", "Portero", "Defensa 1", "Defensa 2", "Medio", "Delantero", "Suplente",
}

// ensurePlayers siembra la plantilla de cada equipo.
//
// El dorsal 1 es el portero y el dorsal 10 el capitan, para que el flujo de
// mesa tecnica y el cuadro de honor (Valla Menos Vencida) tengan datos.
func ensurePlayers(ctx context.Context, pool *postgres.Pool, tournamentID string, teams []seededTeam) error {
	q := pool.Pool

	for _, t := range teams {
		var count int
		if err := q.QueryRow(ctx,
			`SELECT COUNT(*) FROM players WHERE team_id = $1`, t.ID).Scan(&count); err != nil {
			return fmt.Errorf("no se pudo contar la plantilla de %s: %w", t.Seed.Name, err)
		}
		if count > 0 {
			continue
		}

		for i, name := range devPlayerNames {
			fullName := fmt.Sprintf("%s %s", name, t.Seed.CaptainName)
			jersey := i + 2
			if i == 0 {
				jersey = 10 // el capitan lleva el 10
			}
			if i == 1 {
				jersey = 1 // el portero lleva el 1
			}

			_, err := q.Exec(ctx, `
				INSERT INTO players (tournament_id, team_id, full_name, jersey_number,
				                     is_goalkeeper, is_captain)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, tournamentID, t.ID, fullName, jersey, i == 1, i == 0)
			if err != nil {
				return fmt.Errorf("no se pudo crear el jugador %s: %w", fullName, err)
			}
		}
	}
	return nil
}

package main

import (
	"context"
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// teamSeed describe un equipo de desarrollo a sembrar.
type teamSeed struct {
	Name         string
	Urbanization string
	ColorHex     string
	CaptainName  string
	AccessCode   string
}

// devTeams son los equipos de la copa de desarrollo.
var devTeams = []teamSeed{
	{"Los Olivos FC", "Los Olivos", "#10b981", "Carlos Mendez", "OLIVOS"},
	{"Altos del Pinar", "Altos del Pinar", "#3b82f6", "Luis Rojas", "PINAR"},
	{"Villa Verde", "Villa Verde", "#f59e0b", "Ana Torres", "VERDE"},
	{"El Rosal", "El Rosal", "#ef4444", "Jorge Silva", "ROSAL"},
}

// seededTeam es un equipo ya persistido, con su invitacion canjeada.
type seededTeam struct {
	ID   string
	Seed teamSeed
}

// ensureTeams crea las invitaciones y los equipos, canjeando cada invitacion
// como lo haria un capitan: la invitacion queda REDEEMED y el equipo guarda
// el hash Argon2id del PIN indicado (SEED_CAPTAIN_PIN). Si el equipo ya
// existe con otro PIN, se rota el hash para que el del entorno mande.
func ensureTeams(ctx context.Context, pool *postgres.Pool, tournamentID string, hasher ports.PasswordHasher, captainPIN string) ([]seededTeam, error) {
	q := pool.Pool
	ids := idgen.New()

	pinHash, err := hasher.Hash(captainPIN)
	if err != nil {
		return nil, fmt.Errorf("no se pudo hashear el PIN: %w", err)
	}

	out := make([]seededTeam, 0, len(devTeams))

	for _, ts := range devTeams {
		var teamID, currentPINHash string
		err := q.QueryRow(ctx,
			`SELECT id, captain_pin_hash FROM teams WHERE tournament_id = $1 AND name = $2`,
			tournamentID, ts.Name).Scan(&teamID, &currentPINHash)
		if err == nil {
			if !hasher.Verify(currentPINHash, captainPIN) {
				if _, uerr := q.Exec(ctx,
					`UPDATE teams SET captain_pin_hash = $1, updated_at_utc = now() WHERE id = $2`,
					pinHash, teamID); uerr != nil {
					return nil, fmt.Errorf("no se pudo actualizar el PIN del equipo %s: %w", ts.Name, uerr)
				}
			}
			out = append(out, seededTeam{ID: teamID, Seed: ts})
			continue
		}

		token, err := ids.InvitationToken(devTournamentSlug)
		if err != nil {
			return nil, fmt.Errorf("no se pudo generar el token de %s: %w", ts.Name, err)
		}

		var invID string
		err = q.QueryRow(ctx, `
			INSERT INTO invitations (tournament_id, token, urbanization, status, redeemed_at_utc)
			VALUES ($1, $2, $3, 'REDEEMED', now())
			RETURNING id
		`, tournamentID, token, ts.Urbanization).Scan(&invID)
		if err != nil {
			return nil, fmt.Errorf("no se pudo crear la invitacion de %s: %w", ts.Name, err)
		}

		err = q.QueryRow(ctx, `
			INSERT INTO teams (tournament_id, invitation_id, name, urbanization,
			                   color_hex, captain_name, access_code, captain_pin_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`, tournamentID, invID, ts.Name, ts.Urbanization, ts.ColorHex,
			ts.CaptainName, ts.AccessCode, pinHash).Scan(&teamID)
		if err != nil {
			return nil, fmt.Errorf("no se pudo crear el equipo %s: %w", ts.Name, err)
		}

		out = append(out, seededTeam{ID: teamID, Seed: ts})
	}

	return out, nil
}

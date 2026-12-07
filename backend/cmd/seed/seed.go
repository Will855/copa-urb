package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/platform/config"
	"github.com/copaurb/futsalpro/backend/internal/usecase/auth"
)

// Credenciales de desarrollo. NUNCA usar en produccion: el seed solo corre
// contra la base local.
const (
	devAdminEmail     = "admin@copaurb.local"
	devAdminPassword  = "admin-dev-2026"
	devCaptainPIN     = "123456"
	devTournamentSlug = "copa-inter-urb-2026"
)

// seed ejecuta la siembra completa.
func seed(ctx context.Context, cfg *config.Config, log *slog.Logger) error {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Se usa el hasher real de auth para que los hashes sembrados sean
	// verificables por el login: sembrar con otro formato dejaria el seed
	// inutil.
	hasher := auth.NewArgon2Hasher()

	adminID, err := ensureAdmin(ctx, pool, hasher)
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	log.Info("seed_admin", "email", devAdminEmail)

	tournamentID, err := ensureTournament(ctx, pool, adminID)
	if err != nil {
		return fmt.Errorf("torneo: %w", err)
	}
	log.Info("seed_tournament", "id", tournamentID, "slug", devTournamentSlug)

	teams, err := ensureTeams(ctx, pool, tournamentID, hasher)
	if err != nil {
		return fmt.Errorf("equipos: %w", err)
	}
	log.Info("seed_teams", "count", len(teams))

	if err := ensurePlayers(ctx, pool, tournamentID, teams); err != nil {
		return fmt.Errorf("jugadores: %w", err)
	}

	if err := ensureMatches(ctx, pool, tournamentID, teams); err != nil {
		return fmt.Errorf("partidos: %w", err)
	}

	return nil
}

// dbPool es el alias del pool para que los archivos de siembra sean legibles.
type dbPool = pgxpool.Pool

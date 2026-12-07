// Package tournament implementa el repositorio de torneos sobre PostgreSQL.
//
// SQL a mano con pgx v5: sin ORM, solo parametros posicionales.
package tournament

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// Repository persiste los torneos en la tabla tournaments.
type Repository struct {
	txManager *postgres.TxManager
}

// NewRepository crea el repositorio de torneos.
func NewRepository(txManager *postgres.TxManager) *Repository {
	return &Repository{txManager: txManager}
}

// columnasTorneo es la lista de columnas usada por todos los SELECT.
//
// Se mantiene en una constante para que el scan y las consultas no se
// desincronicen.
const columnasTorneo = `id, slug, name, status, created_by_user_id, max_teams, min_players, max_players,
	registration_deadline_utc, half_duration_minutes, clock_type, timeouts_per_half,
	accumulated_fouls_limit, yellow_cards_suspension, red_card_penalty_minutes,
	tiebreakers, created_at_utc, updated_at_utc`

// Create inserta un torneo nuevo.
//
// La violacion de unicidad del slug se traduce a CONFLICT para que el
// cliente reciba un 409 y no un 500.
func (r *Repository) Create(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	const sql = `
		INSERT INTO tournaments (
			slug, name, status, created_by_user_id, max_teams, min_players, max_players,
			registration_deadline_utc, half_duration_minutes, clock_type, timeouts_per_half,
			accumulated_fouls_limit, yellow_cards_suspension, red_card_penalty_minutes,
			tiebreakers, created_at_utc, updated_at_utc
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, now(), now())
		RETURNING ` + columnasTorneo

	createdBy, err := nullUUIDArg(t.CreatedByUserID)
	if err != nil {
		return nil, err
	}

	row := r.txManager.Resolve(ctx).QueryRow(ctx, sql,
		t.Slug,
		t.Name,
		string(t.Status),
		createdBy,
		t.MaxTeams,
		t.MinPlayers,
		t.MaxPlayers,
		t.RegistrationDeadlineUTC,
		t.HalfDurationMinutes,
		string(t.ClockType),
		t.TimeoutsPerHalf,
		t.AccumulatedFoulsLimit,
		t.YellowCardsSuspension,
		t.RedCardPenaltyMinutes,
		t.Tiebreakers,
	)

	return scanTournament(row)
}

// GetByID devuelve el torneo por su identificador.
//
// Devuelve (nil, nil) si no existe: el caso de uso traduce el ausencia a
// NOT_FOUND.
func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Tournament, error) {
	const sql = `SELECT ` + columnasTorneo + ` FROM tournaments WHERE id = $1`

	arg, err := uuidArg(id)
	if err != nil {
		return nil, err
	}

	t, err := scanTournament(r.txManager.Resolve(ctx).QueryRow(ctx, sql, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tournament: no se pudo leer el torneo por id: %w", err)
	}
	return t, nil
}

// GetBySlug devuelve el torneo por su slug publico.
func (r *Repository) GetBySlug(ctx context.Context, slug string) (*domain.Tournament, error) {
	const sql = `SELECT ` + columnasTorneo + ` FROM tournaments WHERE slug = $1`

	t, err := scanTournament(r.txManager.Resolve(ctx).QueryRow(ctx, sql, slug))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tournament: no se pudo leer el torneo por slug: %w", err)
	}
	return t, nil
}

// SlugExists indica si ya hay un torneo con ese slug.
func (r *Repository) SlugExists(ctx context.Context, slug string) (bool, error) {
	const sql = `SELECT EXISTS (SELECT 1 FROM tournaments WHERE slug = $1)`

	var exists bool
	if err := r.txManager.Resolve(ctx).QueryRow(ctx, sql, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("tournament: no se pudo comprobar la unicidad del slug: %w", err)
	}
	return exists, nil
}

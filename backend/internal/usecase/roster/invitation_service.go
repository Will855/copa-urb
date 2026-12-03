package roster

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// maxTokenAttempts acota los reintentos ante colision de token.
const maxTokenAttempts = 5

// Service implementa los casos de uso administrativos de invitaciones.
type Service struct {
	repo     Repository
	capacity TournamentCapacityProvider
	ids      idgen.Generator
	clock    clock.Clock
}

// NewService construye el servicio de invitaciones.
func NewService(repo Repository, capacity TournamentCapacityProvider, ids idgen.Generator, clk clock.Clock) *Service {
	return &Service{repo: repo, capacity: capacity, ids: ids, clock: clk}
}

// GenerateToken crea una invitacion AVAILABLE para una urbanizacion.
//
// Regla de negocio (docs 02 §3.3): el numero de invitaciones activas
// (AVAILABLE) no puede superar tournament.max_teams.
func (s *Service) GenerateToken(ctx context.Context, tournamentID, urbanization string) (domain.Invitation, error) {
	if err := domain.ValidUrbanization(urbanization); err != nil {
		return domain.Invitation{}, err
	}

	maxTeams, err := s.capacity.MaxTeams(ctx, tournamentID)
	if err != nil {
		return domain.Invitation{}, err
	}

	active, err := s.repo.CountActive(ctx, tournamentID)
	if err != nil {
		return domain.Invitation{}, err
	}
	if active >= maxTeams {
		return domain.Invitation{}, domain.ErrTournamentFull(maxTeams)
	}

	slug := SlugFrom(urbanization)
	for attempt := 0; attempt < maxTokenAttempts; attempt++ {
		token, err := s.ids.InvitationToken(slug)
		if err != nil {
			return domain.Invitation{}, fmt.Errorf("roster: no se pudo generar el token: %w", err)
		}
		id, err := s.ids.UUID()
		if err != nil {
			return domain.Invitation{}, fmt.Errorf("roster: no se pudo generar el id de invitacion: %w", err)
		}

		inv := domain.Invitation{
			ID:           id,
			TournamentID: tournamentID,
			Token:        token,
			Urbanization: urbanization,
			Status:       domain.InvitationAvailable,
			CreatedAtUTC: s.clock.NowUTC(),
		}

		created, err := s.repo.Create(ctx, inv)
		if err == nil {
			return created, nil
		}
		if errors.Is(err, domain.ErrTokenCollision) {
			continue
		}
		return domain.Invitation{}, err
	}
	return domain.Invitation{}, fmt.Errorf("roster: no se pudo generar un token unico tras %d intentos", maxTokenAttempts)
}

// ListTokens devuelve las invitaciones del torneo con su estado actual.
func (s *Service) ListTokens(ctx context.Context, tournamentID string) ([]domain.Invitation, error) {
	return s.repo.ListByTournament(ctx, tournamentID)
}

// RevokeToken revoca una invitacion disponible.
func (s *Service) RevokeToken(ctx context.Context, id string) error {
	inv, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if _, err := inv.Revoke(); err != nil {
		return err
	}
	return s.repo.Revoke(ctx, id)
}

// SlugFrom normaliza un texto para usarlo como SLUG dentro del token.
// No forma parte del dominio de invitaciones: es una normalizacion de
// presentacion usada al generar el token legible.
func SlugFrom(text string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(text) {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}

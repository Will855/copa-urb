package tournament

import (
	"context"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// UpdateConfig aplica un PATCH parcial sobre la configuracion de un torneo.
//
// Solo se tocan los campos presentes en el parche. Tras aplicarlo se
// revalidan TODAS las reglas (no solo las tocadas) porque un cambio parcial
// puede dejar la configuracion incoherente (por ejemplo subir min_players
// por encima de max_players).
//
// Si max_players baja por debajo de los jugadores ya inscritos, la
// operacion se rechaza: la configuracion no puede contradecir la realidad.
func (s *Service) UpdateConfig(ctx context.Context, id string, patch ConfigPatch) (*domain.Tournament, error) {
	if patch.IsEmpty() {
		return nil, contract.Validation("no se envio ningun campo a actualizar", nil)
	}

	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, domain.ErrorTorneoNoEncontrado(id)
	}

	// Estado: la transicion debe ser valida antes de tocar nada.
	if patch.Status != nil && *patch.Status != current.Status {
		if !domain.CanTransition(current.Status, *patch.Status) {
			return nil, domain.ErrorTransicionInvalida(current.Status, *patch.Status)
		}
	}

	// Slug: si cambia, debe seguir siendo valido y unico.
	if patch.Slug != nil && *patch.Slug != current.Slug {
		if err := domain.ValidateSlug(*patch.Slug); err != nil {
			return nil, err
		}
		exists, err := s.repo.SlugExists(ctx, *patch.Slug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, domain.ErrorSlugDuplicado(*patch.Slug)
		}
	}

	// Max_players no puede quedar por debajo de la plantilla ya inscrita.
	if patch.MaxPlayers != nil && *patch.MaxPlayers != current.MaxPlayers {
		if err := s.checkMaxPlayersAgainstRoster(ctx, current.ID, *patch.MaxPlayers); err != nil {
			return nil, err
		}
	}

	updated := *current
	patch.apply(&updated)

	if err := domain.RulesOf(updated).Validate(); err != nil {
		return nil, err
	}

	saved, err := s.repo.Update(ctx, &updated)
	if err != nil {
		return nil, err
	}

	s.publishUpdated(saved)
	return saved, nil
}

// checkMaxPlayersAgainstRoster consulta al modulo de roster el numero de
// jugadores inscritos y rechaza un cupo insuficiente.
//
// Si el modulo de roster no esta disponible (RosterCounter nil), la
// comprobacion se omite: es preferible no bloquear al administrador que
// dejar el torneo inconsistente.
func (s *Service) checkMaxPlayersAgainstRoster(ctx context.Context, tournamentID string, maxPlayers int) error {
	if s.roster == nil {
		return nil
	}
	currentPlayers, err := s.roster.CountPlayersInTeam(ctx, tournamentID)
	if err != nil {
		return domain.ErrorRosterIndisponible(err)
	}
	if currentPlayers > maxPlayers {
		return domain.ErrorMaxPlayersInvalido(maxPlayers, currentPlayers)
	}
	return nil
}

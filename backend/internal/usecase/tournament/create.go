package tournament

import (
	"context"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// CreateInput son los datos de alta de un torneo.
//
// Los campos numericos son punteros para distinguir "no enviado" de "cero":
// el valor por defecto se aplica cuando el campo no viene, igual que los
// defaults del esquema.
type CreateInput struct {
	Slug                    string
	Name                    string
	Status                  *domain.Status
	MaxTeams                *int
	MinPlayers              *int
	MaxPlayers              *int
	RegistrationDeadlineUTC time.Time
	HalfDurationMinutes     *int
	ClockType               *domain.ClockType
	TimeoutsPerHalf         *int
	AccumulatedFoulsLimit   *int
	YellowCardsSuspension   *int
	RedCardPenaltyMinutes   *int
	Tiebreakers             *[]string
}

// Create da de alta un torneo nuevo.
//
// Valida el formato del slug, su unicidad y TODAS las reglas de configuracion
// antes de persistir. La unicidad se comprueba de forma optimista y la
// violacion de unicidad de Postgres se traduce a conflicto en el adaptador.
func (s *Service) Create(ctx context.Context, in CreateInput) (*domain.Tournament, error) {
	if err := domain.ValidateSlug(in.Slug); err != nil {
		return nil, err
	}
	if in.Name == "" {
		return nil, contract.Validation("el nombre del torneo es obligatorio", map[string]any{
			"field": "name",
		})
	}
	if in.RegistrationDeadlineUTC.IsZero() {
		return nil, contract.Validation("la fecha de cierre de inscripcion es obligatoria", map[string]any{
			"field": "registrationDeadlineUtc",
		})
	}

	exists, err := s.repo.SlugExists(ctx, in.Slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrorSlugDuplicado(in.Slug)
	}

	t := buildTournament(in, currentUserID(ctx))

	if err := domain.RulesOf(*t).Validate(); err != nil {
		return nil, err
	}

	created, err := s.repo.Create(ctx, t)
	if err != nil {
		return nil, err
	}

	s.publishUpdated(created)
	return created, nil
}

// buildTournament arma la entidad inicial aplicando los defaults de las
// reglas que el administrador no envio.
func buildTournament(in CreateInput, createdBy string) *domain.Tournament {
	t := &domain.Tournament{
		Slug:                    in.Slug,
		Name:                    in.Name,
		Status:                  domain.StatusDraft,
		CreatedByUserID:         createdBy,
		MaxTeams:                domain.MaxTeamsDefault,
		MinPlayers:              domain.MinPlayersDefault,
		MaxPlayers:              domain.MaxPlayersDefault,
		RegistrationDeadlineUTC: in.RegistrationDeadlineUTC.UTC(),
		HalfDurationMinutes:     domain.HalfDurationDefault,
		ClockType:               domain.ClockTypeStoppage,
		TimeoutsPerHalf:         domain.TimeoutsPerHalfDefault,
		AccumulatedFoulsLimit:   domain.AccumulatedFoulsLimitDefault,
		YellowCardsSuspension:   domain.YellowCardsSuspensionDefault,
		RedCardPenaltyMinutes:   domain.RedCardPenaltyMinutesDefault,
		Tiebreakers:             domain.DefaultTiebreakersAsStrings(),
	}

	if in.Status != nil {
		t.Status = *in.Status
	}
	if in.MaxTeams != nil {
		t.MaxTeams = *in.MaxTeams
	}
	if in.MinPlayers != nil {
		t.MinPlayers = *in.MinPlayers
	}
	if in.MaxPlayers != nil {
		t.MaxPlayers = *in.MaxPlayers
	}
	if in.HalfDurationMinutes != nil {
		t.HalfDurationMinutes = *in.HalfDurationMinutes
	}
	if in.ClockType != nil {
		t.ClockType = *in.ClockType
	}
	if in.TimeoutsPerHalf != nil {
		t.TimeoutsPerHalf = *in.TimeoutsPerHalf
	}
	if in.AccumulatedFoulsLimit != nil {
		t.AccumulatedFoulsLimit = *in.AccumulatedFoulsLimit
	}
	if in.YellowCardsSuspension != nil {
		t.YellowCardsSuspension = *in.YellowCardsSuspension
	}
	if in.RedCardPenaltyMinutes != nil {
		t.RedCardPenaltyMinutes = *in.RedCardPenaltyMinutes
	}
	if in.Tiebreakers != nil {
		t.Tiebreakers = *in.Tiebreakers
	}

	return t
}

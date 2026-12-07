package tournament

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// ConfigPatch representa un cambio parcial de la configuracion de un torneo.
//
// Los punteros nil significan "campo ausente": el PATCH solo toca lo que el
// administrador envio. El DTO HTTP se traduce a esta estructura y el caso de
// uso la aplica sobre la entidad persistida.
type ConfigPatch struct {
	Slug                    *string
	Name                    *string
	MaxTeams                *int
	MinPlayers              *int
	MaxPlayers              *int
	RegistrationDeadlineUTC *time.Time
	HalfDurationMinutes     *int
	ClockType               *domain.ClockType
	TimeoutsPerHalf         *int
	AccumulatedFoulsLimit   *int
	YellowCardsSuspension   *int
	RedCardPenaltyMinutes   *int
	Tiebreakers             *[]string
	Status                  *domain.Status
}

// IsEmpty indica si el parche no toca ningun campo.
func (p ConfigPatch) IsEmpty() bool {
	return p.Slug == nil &&
		p.Name == nil &&
		p.MaxTeams == nil &&
		p.MinPlayers == nil &&
		p.MaxPlayers == nil &&
		p.RegistrationDeadlineUTC == nil &&
		p.HalfDurationMinutes == nil &&
		p.ClockType == nil &&
		p.TimeoutsPerHalf == nil &&
		p.AccumulatedFoulsLimit == nil &&
		p.YellowCardsSuspension == nil &&
		p.RedCardPenaltyMinutes == nil &&
		p.Tiebreakers == nil &&
		p.Status == nil
}

// apply muta la entidad con los campos presentes en el parche.
//
// Devuelve false si no habia nada que aplicar.
func (p ConfigPatch) apply(t *domain.Tournament) bool {
	applied := false

	if p.Slug != nil {
		t.Slug = *p.Slug
		applied = true
	}
	if p.Name != nil {
		t.Name = *p.Name
		applied = true
	}
	if p.MaxTeams != nil {
		t.MaxTeams = *p.MaxTeams
		applied = true
	}
	if p.MinPlayers != nil {
		t.MinPlayers = *p.MinPlayers
		applied = true
	}
	if p.MaxPlayers != nil {
		t.MaxPlayers = *p.MaxPlayers
		applied = true
	}
	if p.RegistrationDeadlineUTC != nil {
		t.RegistrationDeadlineUTC = *p.RegistrationDeadlineUTC
		applied = true
	}
	if p.HalfDurationMinutes != nil {
		t.HalfDurationMinutes = *p.HalfDurationMinutes
		applied = true
	}
	if p.ClockType != nil {
		t.ClockType = *p.ClockType
		applied = true
	}
	if p.TimeoutsPerHalf != nil {
		t.TimeoutsPerHalf = *p.TimeoutsPerHalf
		applied = true
	}
	if p.AccumulatedFoulsLimit != nil {
		t.AccumulatedFoulsLimit = *p.AccumulatedFoulsLimit
		applied = true
	}
	if p.YellowCardsSuspension != nil {
		t.YellowCardsSuspension = *p.YellowCardsSuspension
		applied = true
	}
	if p.RedCardPenaltyMinutes != nil {
		t.RedCardPenaltyMinutes = *p.RedCardPenaltyMinutes
		applied = true
	}
	if p.Tiebreakers != nil {
		// Se copia para que la entidad no comparta memoria con el DTO.
		t.Tiebreakers = append([]string(nil), (*p.Tiebreakers)...)
		applied = true
	}
	if p.Status != nil {
		t.Status = *p.Status
		applied = true
	}

	return applied
}

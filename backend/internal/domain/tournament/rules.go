package tournament

import (
	"regexp"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Limites de las reglas configurables del torneo.
//
// Reflejan las constraints del esquema (migrations/0001_init.up.sql). El
// dominio los vuelve a comprobar para poder responder con un error claro
// antes de tocar la base de datos, y para que la validacion no dependa
// exclusivamente de Postgres.
const (
	MinMaxTeams = 2
	MaxMaxTeams = 64

	MinMinPlayers = 3
	MaxMinPlayers = 30

	MaxMaxPlayers = 30

	MinHalfDurationMinutes = 5
	MaxHalfDurationMinutes = 45

	MinTimeoutsPerHalf = 0
	MaxTimeoutsPerHalf = 5

	MinAccumulatedFoulsLimit = 3
	MaxAccumulatedFoulsLimit = 15

	MinYellowCardsSuspension = 1
	MaxYellowCardsSuspension = 10

	MinRedCardPenaltyMinutes = 1
	MaxRedCardPenaltyMinutes = 10

	MinSlugLength = 3
	MaxSlugLength = 64
)

// Valores por defecto de las reglas.
//
// Coinciden con los DEFAULT del esquema: el administrador ve un torneo con
// una configuracion razonable y la ajusta desde el panel.
const (
	MaxTeamsDefault              = 8
	MinPlayersDefault            = 5
	MaxPlayersDefault            = 12
	HalfDurationDefault          = 15
	TimeoutsPerHalfDefault       = 1
	AccumulatedFoulsLimitDefault = 5
	YellowCardsSuspensionDefault = 2
	RedCardPenaltyMinutesDefault = 2
)

// slugPattern admite minusculas, digitos y guiones simples: el slug viaja en
// URLs publicas, asi que debe ser estable y legible.
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Rules es la vista de validacion de la configuracion de un torneo.
//
// Se separa de la entidad porque la entidad transporta tambien identidad y
// timestamps, que no forman parte de las reglas de juego.
type Rules struct {
	MaxTeams              int
	MinPlayers            int
	MaxPlayers            int
	HalfDurationMinutes   int
	ClockType             ClockType
	TimeoutsPerHalf       int
	AccumulatedFoulsLimit int
	YellowCardsSuspension int
	RedCardPenaltyMinutes int
	Tiebreakers           []string
}

// RulesOf extrae las reglas de una entidad persistida.
func RulesOf(t Tournament) Rules {
	return Rules{
		MaxTeams:              t.MaxTeams,
		MinPlayers:            t.MinPlayers,
		MaxPlayers:            t.MaxPlayers,
		HalfDurationMinutes:   t.HalfDurationMinutes,
		ClockType:             t.ClockType,
		TimeoutsPerHalf:       t.TimeoutsPerHalf,
		AccumulatedFoulsLimit: t.AccumulatedFoulsLimit,
		YellowCardsSuspension: t.YellowCardsSuspension,
		RedCardPenaltyMinutes: t.RedCardPenaltyMinutes,
		Tiebreakers:           t.Tiebreakers,
	}
}

// Validate comprueba todas las reglas de configuracion.
//
// Devuelve nil si todo es correcto; en caso contrario devuelve un
// VALIDATION_ERROR con el detalle de cada campo fallido, de modo que el
// panel de administracion pueda señalar el problema exacto.
func (r Rules) Validate() *contract.AppError {
	details := map[string]any{}

	if r.MaxTeams < MinMaxTeams || r.MaxTeams > MaxMaxTeams {
		details["maxTeams"] = map[string]any{
			"min":    MinMaxTeams,
			"max":    MaxMaxTeams,
			"actual": r.MaxTeams,
		}
	}

	if r.MinPlayers < MinMinPlayers || r.MinPlayers > MaxMinPlayers {
		details["minPlayers"] = map[string]any{
			"min":    MinMinPlayers,
			"max":    MaxMinPlayers,
			"actual": r.MinPlayers,
		}
	}

	if r.MaxPlayers < r.MinPlayers || r.MaxPlayers > MaxMaxPlayers {
		details["maxPlayers"] = map[string]any{
			"min":       r.MinPlayers,
			"max":       MaxMaxPlayers,
			"actual":    r.MaxPlayers,
			"minPlayer": r.MinPlayers,
		}
	}

	if r.HalfDurationMinutes < MinHalfDurationMinutes || r.HalfDurationMinutes > MaxHalfDurationMinutes {
		details["halfDurationMinutes"] = map[string]any{
			"min":    MinHalfDurationMinutes,
			"max":    MaxHalfDurationMinutes,
			"actual": r.HalfDurationMinutes,
		}
	}

	if !r.ClockType.Valid() {
		details["clockType"] = map[string]any{
			"allowed": []string{string(ClockTypeRunning), string(ClockTypeStoppage)},
			"actual":  string(r.ClockType),
		}
	}

	if r.TimeoutsPerHalf < MinTimeoutsPerHalf || r.TimeoutsPerHalf > MaxTimeoutsPerHalf {
		details["timeoutsPerHalf"] = map[string]any{
			"min":    MinTimeoutsPerHalf,
			"max":    MaxTimeoutsPerHalf,
			"actual": r.TimeoutsPerHalf,
		}
	}

	if r.AccumulatedFoulsLimit < MinAccumulatedFoulsLimit || r.AccumulatedFoulsLimit > MaxAccumulatedFoulsLimit {
		details["accumulatedFoulsLimit"] = map[string]any{
			"min":    MinAccumulatedFoulsLimit,
			"max":    MaxAccumulatedFoulsLimit,
			"actual": r.AccumulatedFoulsLimit,
		}
	}

	if r.YellowCardsSuspension < MinYellowCardsSuspension || r.YellowCardsSuspension > MaxYellowCardsSuspension {
		details["yellowCardsSuspension"] = map[string]any{
			"min":    MinYellowCardsSuspension,
			"max":    MaxYellowCardsSuspension,
			"actual": r.YellowCardsSuspension,
		}
	}

	if r.RedCardPenaltyMinutes < MinRedCardPenaltyMinutes || r.RedCardPenaltyMinutes > MaxRedCardPenaltyMinutes {
		details["redCardPenaltyMinutes"] = map[string]any{
			"min":    MinRedCardPenaltyMinutes,
			"max":    MaxRedCardPenaltyMinutes,
			"actual": r.RedCardPenaltyMinutes,
		}
	}

	if _, err := ParseTiebreakers(r.Tiebreakers); err != nil {
		details["tiebreakers"] = map[string]any{
			"reason":  err.Message,
			"allowed": tiebreakerNames(),
		}
	}

	if len(details) == 0 {
		return nil
	}
	return ErrorReglasInvalidas(details)
}

// ValidateSlug comprueba el formato del slug publico del torneo.
func ValidateSlug(slug string) *contract.AppError {
	if len(slug) < MinSlugLength || len(slug) > MaxSlugLength {
		return ErrorSlugInvalido(slug)
	}
	if !slugPattern.MatchString(slug) {
		return ErrorSlugInvalido(slug)
	}
	return nil
}

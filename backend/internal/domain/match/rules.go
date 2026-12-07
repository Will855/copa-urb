package match

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Rules son las reglas de un torneo.
//
// Ninguna regla esta quemada en el codigo: todas llegan desde la
// configuracion del torneo (tournaments.half_duration_minutes,
// timeouts_per_half, accumulated_fouls_limit, clock_type...).
type Rules struct {
	HalfDurationMinutes   int
	TimeoutsPerHalf       int
	AccumulatedFoulsLimit int
	YellowCardsSuspension int
	RedCardPenaltyMinutes int
	ClockType             ClockType
}

// DefaultRules devuelve las reglas por defecto de la migracion inicial.
// Solo se usan como red de seguridad: en produccion las provee el torneo.
func DefaultRules() Rules {
	return Rules{
		HalfDurationMinutes:   15,
		TimeoutsPerHalf:       1,
		AccumulatedFoulsLimit: 5,
		YellowCardsSuspension: 2,
		RedCardPenaltyMinutes: 2,
		ClockType:             ClockStoppage,
	}
}

// TournamentRulesProvider entrega las reglas de un torneo.
//
// La implementa el modulo `tournament` (no lo implementa este paquete):
// patron "consumer owns the interface" para no depender de otro modulo.
type TournamentRulesProvider interface {
	GetRules(ctx context.Context, tournamentID string) (Rules, error)
}

// PlayerTeamLookup resuelve a que equipo pertenece un jugador.
//
// Se usa para validar que el MVP del cierre pertenece a uno de los dos
// equipos del partido.
type PlayerTeamLookup interface {
	TeamOfPlayer(ctx context.Context, tournamentID, playerID string) (string, error)
}

// PeriodOffset devuelve el offset de minutos del periodo con estas reglas.
func (r Rules) PeriodOffset(period int) int {
	return MinutePeriodOffset(period, r.HalfDurationMinutes)
}

// OfficialMinute calcula el minuto oficial con estas reglas.
func (r Rules) OfficialMinute(period int, elapsedMS int64) int {
	return OfficialMinute(period, elapsedMS, r.HalfDurationMinutes)
}

// CheckTimeout valida que el equipo tenga timeouts disponibles en el periodo.
//
// El limite es por periodo: al cambiar de periodo los timeouts used se
// reinician (regla oficial de futsal).
func (r Rules) CheckTimeout(used int) error {
	if used >= r.TimeoutsPerHalf {
		return ErrTimeoutLimitReached
	}
	return nil
}

// FoulLimitReached indica si el equipo ya alcanzo el limite de faltas
// acumuladas del periodo.
//
// La falta SIEMPRE se registra: el limite no bloquea el acta (un equipo puede
// cometer mas faltas que el limite durante el partido), solo se marca en los
// metadatos del evento para que la UI y el modulo de estadisticas lo tengan
// en cuenta.
func (r Rules) FoulLimitReached(used int) bool {
	return used >= r.AccumulatedFoulsLimit
}

// IsStoppage indica si el torneo usa reloj cronometrado (se detiene por
// faltas y timeouts).
func (r Rules) IsStoppage() bool { return r.ClockType == ClockStoppage }

// ValidateMVP comprueba que el MVP pertenezca a uno de los equipos del partido.
func ValidateMVP(playerTeamID, homeTeamID, awayTeamID string) error {
	if playerTeamID == "" {
		return ErrMVPMissing
	}
	if playerTeamID != homeTeamID && playerTeamID != awayTeamID {
		return contract.Validation("el MVP debe pertenecer a uno de los equipos del partido", map[string]any{
			"playerTeamId": playerTeamID,
		})
	}
	return nil
}

// ValidatePlayerTeam comprueba que un jugador pertenezca al equipo indicado.
func ValidatePlayerTeam(playerTeamID, teamID string) error {
	if playerTeamID == "" || playerTeamID != teamID {
		return contract.Validation("el jugador no pertenece al equipo indicado", map[string]any{
			"teamId": teamID,
		})
	}
	return nil
}

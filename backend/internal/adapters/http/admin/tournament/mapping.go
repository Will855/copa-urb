package tournament

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// toCreateInput traduce el DTO de alta al caso de uso.
func toCreateInput(req CreateTournamentRequest) (uc.CreateInput, error) {
	deadline, err := parseTime(req.RegistrationDeadlineUTC)
	if err != nil {
		return uc.CreateInput{}, err
	}

	var status *domain.Status
	if req.Status != "" {
		s := domain.Status(req.Status)
		if !s.Valid() {
			return uc.CreateInput{}, invalidStatus(req.Status)
		}
		status = &s
	}

	var clockType *domain.ClockType
	if req.ClockType != "" {
		ct := domain.ClockType(req.ClockType)
		if !ct.Valid() {
			return uc.CreateInput{}, invalidClockType(req.ClockType)
		}
		clockType = &ct
	}

	in := uc.CreateInput{
		Slug:                    req.Slug,
		Name:                    req.Name,
		Status:                  status,
		MaxTeams:                req.MaxTeams,
		MinPlayers:              req.MinPlayers,
		MaxPlayers:              req.MaxPlayers,
		RegistrationDeadlineUTC: deadline,
		HalfDurationMinutes:     req.HalfDurationMinutes,
		ClockType:               clockType,
		TimeoutsPerHalf:         req.TimeoutsPerHalf,
		AccumulatedFoulsLimit:   req.AccumulatedFoulsLimit,
		YellowCardsSuspension:   req.YellowCardsSuspension,
		RedCardPenaltyMinutes:   req.RedCardPenaltyMinutes,
	}
	if req.Tiebreakers != nil {
		in.Tiebreakers = &req.Tiebreakers
	}
	return in, nil
}

// toConfigPatch traduce el DTO de PATCH al caso de uso.
//
// La traduccion no decide nada: el caso de uso revisa las reglas.
func toConfigPatch(req UpdateConfigRequest) (uc.ConfigPatch, error) {
	patch := uc.ConfigPatch{
		Slug:                    req.Slug,
		Name:                    req.Name,
		MaxTeams:                req.MaxTeams,
		MinPlayers:              req.MinPlayers,
		MaxPlayers:              req.MaxPlayers,
		HalfDurationMinutes:     req.HalfDurationMinutes,
		TimeoutsPerHalf:         req.TimeoutsPerHalf,
		AccumulatedFoulsLimit:   req.AccumulatedFoulsLimit,
		YellowCardsSuspension:   req.YellowCardsSuspension,
		RedCardPenaltyMinutes:   req.RedCardPenaltyMinutes,
		Tiebreakers:             req.Tiebreakers,
	}

	if req.Status != nil {
		s := domain.Status(*req.Status)
		if !s.Valid() {
			return uc.ConfigPatch{}, invalidStatus(*req.Status)
		}
		patch.Status = &s
	}

	if req.ClockType != nil {
		ct := domain.ClockType(*req.ClockType)
		if !ct.Valid() {
			return uc.ConfigPatch{}, invalidClockType(*req.ClockType)
		}
		patch.ClockType = &ct
	}

	if req.RegistrationDeadlineUTC != nil {
		deadline, err := parseTime(*req.RegistrationDeadlineUTC)
		if err != nil {
			return uc.ConfigPatch{}, err
		}
		patch.RegistrationDeadlineUTC = &deadline
	}

	return patch, nil
}

// parseTime parsea un instante RFC 3339.
func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, contract.Validation("la fecha no tiene un formato RFC 3339 valido", map[string]any{
			"field": "registrationDeadlineUtc",
			"value": value,
		})
	}
	return parsed.UTC(), nil
}

// invalidStatus construye el error de estado desconocido.
func invalidStatus(value string) *contract.AppError {
	return contract.Validation("estado de torneo desconocido", map[string]any{
		"field":   "status",
		"value":   value,
		"allowed": []string{"DRAFT", "OPEN", "IN_PROGRESS", "FINISHED"},
	})
}

// invalidClockType construye el error de tipo de reloj desconocido.
func invalidClockType(value string) *contract.AppError {
	return contract.Validation("tipo de reloj desconocido", map[string]any{
		"field":   "clockType",
		"value":   value,
		"allowed": []string{"RUNNING", "STOPPAGE"},
	})
}

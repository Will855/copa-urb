// Package tournament expone los endpoints de administracion de torneos.
//
// Es un adaptador delgado: traduce HTTP <-> caso de uso, sin reglas de
// negocio. Los endpoints exigen rol ADMIN.
package tournament

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// TournamentResponse es la representacion JSON de un torneo.
//
// Los campos se exponen en camelCase: es el contrato que consume el PWA.
type TournamentResponse struct {
	ID                      string   `json:"id"`
	Slug                    string   `json:"slug"`
	Name                    string   `json:"name"`
	Status                  string   `json:"status"`
	CreatedByUserID         string   `json:"createdByUserId,omitempty"`
	MaxTeams                int      `json:"maxTeams"`
	MinPlayers              int      `json:"minPlayers"`
	MaxPlayers              int      `json:"maxPlayers"`
	RegistrationDeadlineUTC string   `json:"registrationDeadlineUtc"`
	HalfDurationMinutes     int      `json:"halfDurationMinutes"`
	ClockType               string   `json:"clockType"`
	TimeoutsPerHalf         int      `json:"timeoutsPerHalf"`
	AccumulatedFoulsLimit   int      `json:"accumulatedFoulsLimit"`
	YellowCardsSuspension   int      `json:"yellowCardsSuspension"`
	RedCardPenaltyMinutes   int      `json:"redCardPenaltyMinutes"`
	Tiebreakers             []string `json:"tiebreakers"`
	CreatedAtUTC            string   `json:"createdAtUtc"`
	UpdatedAtUTC            string   `json:"updatedAtUtc"`
}

// CreateTournamentRequest es el cuerpo de POST /api/v1/admin/tournaments.
//
// Los campos numericos son punteros para distinguir "no enviado" (se aplica
// el default) de "enviado con valor".
type CreateTournamentRequest struct {
	Slug                    string   `json:"slug"`
	Name                    string   `json:"name"`
	Status                  string   `json:"status,omitempty"`
	MaxTeams                *int     `json:"maxTeams,omitempty"`
	MinPlayers              *int     `json:"minPlayers,omitempty"`
	MaxPlayers              *int     `json:"maxPlayers,omitempty"`
	RegistrationDeadlineUTC string   `json:"registrationDeadlineUtc"`
	HalfDurationMinutes     *int     `json:"halfDurationMinutes,omitempty"`
	ClockType               string   `json:"clockType,omitempty"`
	TimeoutsPerHalf         *int     `json:"timeoutsPerHalf,omitempty"`
	AccumulatedFoulsLimit   *int     `json:"accumulatedFoulsLimit,omitempty"`
	YellowCardsSuspension   *int     `json:"yellowCardsSuspension,omitempty"`
	RedCardPenaltyMinutes   *int     `json:"redCardPenaltyMinutes,omitempty"`
	Tiebreakers             []string `json:"tiebreakers,omitempty"`
}

// UpdateConfigRequest es el cuerpo de PATCH /api/v1/admin/tournaments/:id/config.
//
// Todos los campos son opcionales: solo se aplica lo que llega.
type UpdateConfigRequest struct {
	Slug                    *string   `json:"slug,omitempty"`
	Name                    *string   `json:"name,omitempty"`
	Status                  *string   `json:"status,omitempty"`
	MaxTeams                *int      `json:"maxTeams,omitempty"`
	MinPlayers              *int      `json:"minPlayers,omitempty"`
	MaxPlayers              *int      `json:"maxPlayers,omitempty"`
	RegistrationDeadlineUTC *string   `json:"registrationDeadlineUtc,omitempty"`
	HalfDurationMinutes     *int      `json:"halfDurationMinutes,omitempty"`
	ClockType               *string   `json:"clockType,omitempty"`
	TimeoutsPerHalf         *int      `json:"timeoutsPerHalf,omitempty"`
	AccumulatedFoulsLimit   *int      `json:"accumulatedFoulsLimit,omitempty"`
	YellowCardsSuspension   *int      `json:"yellowCardsSuspension,omitempty"`
	RedCardPenaltyMinutes   *int      `json:"redCardPenaltyMinutes,omitempty"`
	Tiebreakers             *[]string `json:"tiebreakers,omitempty"`
}

// ListTournamentsResponse es el cuerpo de GET /api/v1/admin/tournaments.
type ListTournamentsResponse struct {
	Items []TournamentResponse `json:"items"`
	Total int                  `json:"total"`
}

// toResponse mapea la entidad de dominio a su DTO publico.
func toResponse(t domain.Tournament) TournamentResponse {
	return TournamentResponse{
		ID:                      t.ID,
		Slug:                    t.Slug,
		Name:                    t.Name,
		Status:                  string(t.Status),
		CreatedByUserID:         t.CreatedByUserID,
		MaxTeams:                t.MaxTeams,
		MinPlayers:              t.MinPlayers,
		MaxPlayers:              t.MaxPlayers,
		RegistrationDeadlineUTC: formatTime(t.RegistrationDeadlineUTC),
		HalfDurationMinutes:     t.HalfDurationMinutes,
		ClockType:               string(t.ClockType),
		TimeoutsPerHalf:         t.TimeoutsPerHalf,
		AccumulatedFoulsLimit:   t.AccumulatedFoulsLimit,
		YellowCardsSuspension:   t.YellowCardsSuspension,
		RedCardPenaltyMinutes:   t.RedCardPenaltyMinutes,
		Tiebreakers:             t.Tiebreakers,
		CreatedAtUTC:            formatTime(t.CreatedAtUTC),
		UpdatedAtUTC:            formatTime(t.UpdatedAtUTC),
	}
}

// toResponseList mapea una lista de entidades a su DTO publico.
func toResponseList(items []domain.Tournament) []TournamentResponse {
	out := make([]TournamentResponse, 0, len(items))
	for _, t := range items {
		out = append(out, toResponse(t))
	}
	return out
}

// formatTime formatea un instante en RFC 3339 UTC.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

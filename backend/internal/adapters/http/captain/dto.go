package captain

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// RedeemInvitationRequest son los datos para canjar una invitacion.
type RedeemInvitationRequest struct {
	Token        string `json:"token"`
	TeamName     string `json:"teamName"`
	Urbanization string `json:"urbanization"`
	ColorHex     string `json:"colorHex"`
	CaptainName  string `json:"captainName"`
	CaptainPIN   string `json:"captainPin"`
}

// RedeemInvitationResponse confirma el canje y entrega las credenciales.
type RedeemInvitationResponse struct {
	TeamID       string         `json:"teamId"`
	TournamentID string         `json:"tournamentId"`
	TeamName     string         `json:"teamName"`
	AccessCode   string         `json:"accessCode"`
	Captain      PlayerResponse `json:"captain"`
}

// CaptainLoginRequest son las credenciales de reingreso del capitan.
type CaptainLoginRequest struct {
	AccessCode string `json:"accessCode"`
	Token      string `json:"token"`
	PIN        string `json:"pin"`
}

// CaptainLoginResponse entrega el token de sesion del capitan.
type CaptainLoginResponse struct {
	AccessToken  string `json:"accessToken"`
	TeamID       string `json:"teamId"`
	TournamentID string `json:"tournamentId"`
	TeamName     string `json:"teamName"`
}

// CreatePlayerRequest son los datos de alta de un jugador.
type CreatePlayerRequest struct {
	FullName     string `json:"fullName"`
	JerseyNumber int    `json:"jerseyNumber"`
	IsGoalkeeper bool   `json:"isGoalkeeper"`
}

// UpdatePlayerRequest son los campos editables de un jugador.
// Los punteros nil significan "sin cambios".
type UpdatePlayerRequest struct {
	FullName     *string `json:"fullName,omitempty"`
	JerseyNumber *int    `json:"jerseyNumber,omitempty"`
	IsGoalkeeper *bool   `json:"isGoalkeeper,omitempty"`
	IsCaptain    *bool   `json:"isCaptain,omitempty"`
}

// PlayerResponse es la representacion publica de un jugador.
type PlayerResponse struct {
	ID           string `json:"id"`
	TeamID       string `json:"teamId"`
	FullName     string `json:"fullName"`
	JerseyNumber int    `json:"jerseyNumber"`
	IsGoalkeeper bool   `json:"isGoalkeeper"`
	IsCaptain    bool   `json:"isCaptain"`
}

// TeamResponse son los datos publicos del equipo.
type TeamResponse struct {
	ID           string `json:"id"`
	TournamentID string `json:"tournamentId"`
	Name         string `json:"name"`
	Urbanization string `json:"urbanization"`
	ColorHex     string `json:"colorHex"`
	CaptainName  string `json:"captainName"`
	AccessCode   string `json:"accessCode"`
}

// RosterResponse es la plantilla con el estado del plazo de inscripcion.
type RosterResponse struct {
	Team                    TeamResponse     `json:"team"`
	Players                 []PlayerResponse `json:"players"`
	RegistrationDeadlineUTC time.Time        `json:"registrationDeadlineUtc"`
	RegistrationOpen        bool             `json:"registrationOpen"`
	MaxPlayers              int              `json:"maxPlayers"`
	MinPlayers              int              `json:"minPlayers"`
}

// ToPlayerResponse mapea una entidad de dominio a su DTO.
func ToPlayerResponse(p domain.Player) PlayerResponse {
	return PlayerResponse{
		ID:           p.ID,
		TeamID:       p.TeamID,
		FullName:     p.FullName,
		JerseyNumber: p.JerseyNumber,
		IsGoalkeeper: p.IsGoalkeeper,
		IsCaptain:    p.IsCaptain,
	}
}

// ToTeamResponse mapea una entidad de dominio a su DTO.
func ToTeamResponse(t domain.Team) TeamResponse {
	return TeamResponse{
		ID:           t.ID,
		TournamentID: t.TournamentID,
		Name:         t.Name,
		Urbanization: t.Urbanization,
		ColorHex:     t.ColorHex,
		CaptainName:  t.CaptainName,
		AccessCode:   t.AccessCode,
	}
}

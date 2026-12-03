// Package auth expone los endpoints HTTP de autenticacion: login de
// staff, renovacion de sesion y login de capitan.
//
// Los handlers son delgados: solo traducen HTTP <-> caso de uso.
package auth

// LoginRequest es el cuerpo de POST /api/v1/auth/login.
type LoginRequest struct {
	// Email es el correo del usuario de staff (ADMIN o REFEREE).
	Email string `json:"email"`
	// Password es la contrasena en claro (nunca se hashea aqui).
	Password string `json:"password"`
}

// RefreshRequest es el cuerpo de POST /api/v1/auth/refresh.
type RefreshRequest struct {
	// RefreshToken es el token opaco entregado en el login anterior.
	RefreshToken string `json:"refreshToken"`
}

// CaptainLoginRequest es el cuerpo de POST /api/v1/auth/captain/login.
//
// Basta con enviar accessCode o invitationToken: el PIN siempre es
// obligatorio.
type CaptainLoginRequest struct {
	// AccessCode es el codigo de equipo entregado en el canje.
	AccessCode string `json:"accessCode"`
	// InvitationToken es el token de invitacion con el que se registro.
	InvitationToken string `json:"invitationToken"`
	// PIN es el PIN numerico de 6 digitos.
	PIN string `json:"pin"`
}

// TokenResponse es la respuesta de un login o de una renovacion.
type TokenResponse struct {
	// AccessToken es el JWT de vida corta.
	AccessToken string `json:"accessToken"`
	// RefreshToken es el token opaco de renovacion (vacio en el login de
	// capitan, que reingresa con su codigo y su PIN).
	RefreshToken string `json:"refreshToken,omitempty"`
	// TokenType es siempre "Bearer".
	TokenType string `json:"tokenType"`
	// ExpiresIn son los segundos de validez del access token.
	ExpiresIn int `json:"expiresIn"`
	// Role es el rol del principal autenticado.
	Role string `json:"role"`
	// UserID identifica al usuario de staff (vacio para capitanes).
	UserID string `json:"userId,omitempty"`
	// FullName es el nombre del usuario de staff.
	FullName string `json:"fullName,omitempty"`
}

// CaptainLoginResponse es la respuesta del login de capitan.
type CaptainLoginResponse struct {
	// AccessToken es el JWT del capitan, ligado a su equipo y torneo.
	AccessToken string `json:"accessToken"`
	// TokenType es siempre "Bearer".
	TokenType string `json:"tokenType"`
	// ExpiresIn son los segundos de validez del access token.
	ExpiresIn int `json:"expiresIn"`
	// TeamID es el equipo del capitan.
	TeamID string `json:"teamId"`
	// TournamentID es el torneo del equipo.
	TournamentID string `json:"tournamentId"`
	// TeamName es el nombre del equipo.
	TeamName string `json:"teamName"`
}

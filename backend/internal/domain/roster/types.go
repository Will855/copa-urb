// Package roster contiene las entidades y reglas puras del agregado de
// invitaciones, equipos y plantillas (jugadores).
//
// El dominio no conoce infraestructura: solo shared/contract para expresar
// errores de negocio.
package roster

import "time"

// InvitationStatus es el ciclo de vida de una invitacion.
type InvitationStatus string

const (
	// InvitationAvailable: el token puede canjearse.
	InvitationAvailable InvitationStatus = "AVAILABLE"
	// InvitationRedeemed: el token ya creo un equipo.
	InvitationRedeemed InvitationStatus = "REDEEMED"
	// InvitationRevoked: el token fue invalidado por el administrador.
	InvitationRevoked InvitationStatus = "REVOKED"
)

// Invitation es el token de acceso de una urbanizacion a un torneo.
type Invitation struct {
	ID            string
	TournamentID  string
	Token         string
	Urbanization  string
	Status        InvitationStatus
	RedeemedAtUTC *time.Time
	CreatedAtUTC  time.Time
}

// Team es un equipo inscrito en un torneo, creado al canjar una invitacion.
type Team struct {
	ID             string
	TournamentID   string
	InvitationID   string
	Name           string
	Urbanization   string
	ColorHex       string
	CaptainName    string
	AccessCode     string
	CaptainPINHash string
	CreatedAtUTC   time.Time
	UpdatedAtUTC   time.Time
}

// Player es un integrante de la plantilla de un equipo.
type Player struct {
	ID            string
	TournamentID  string
	TeamID        string
	FullName      string
	JerseyNumber  int
	IsGoalkeeper  bool
	IsCaptain     bool
	CreatedAtUTC  time.Time
	UpdatedAtUTC  time.Time
}

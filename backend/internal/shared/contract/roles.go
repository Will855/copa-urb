package contract

// Role identifica el perfil de acceso de un usuario autenticado.
type Role string

const (
	RoleAdmin   Role = "ADMIN"
	RoleReferee Role = "REFEREE"
	RoleCaptain Role = "CAPTAIN"
	RolePublic  Role = "PUBLIC"
)

// Valid indica si el rol es un valor conocido del dominio.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleReferee, RoleCaptain, RolePublic:
		return true
	}
	return false
}

// OperatorRole identifica la tablet fisica en la mesa tecnica.
//
// La segregacion dual es la clave del diseno: el Operador 1 (CLOCK) solo
// muta el cronometro y el Operador 2 (EVENTS) solo muta goles/tarjetas.
// Esta separacion vive en el dominio, no en el handler HTTP.
type OperatorRole string

const (
	OperatorClock  OperatorRole = "CLOCK"
	OperatorEvents OperatorRole = "EVENTS"
	OperatorAdmin  OperatorRole = "ADMIN"
)

// Valid indica si el rol de operador es un valor conocido del dominio.
func (o OperatorRole) Valid() bool {
	switch o {
	case OperatorClock, OperatorEvents, OperatorAdmin:
		return true
	}
	return false
}

// Principal es la identidad autenticada que viaja en el contexto de la peticion.
type Principal struct {
	UserID       string
	Role         Role
	TournamentID string // vacio = alcance global (Admin master)
	TeamID       string // solo para RoleCaptain
}

// IsAdmin indica si el principal tiene permisos administrativos.
func (p Principal) IsAdmin() bool { return p.Role == RoleAdmin }

// Identity es la identidad de un operador de mesa tecnica (dispositivo + rol).
type Identity struct {
	DeviceID     string
	OperatorRole OperatorRole
}

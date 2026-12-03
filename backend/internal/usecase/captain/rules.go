package captain

import (
	"context"
	"time"
)

// Rules son las reglas de torneo que afectan a la plantilla.
//
// Nunca se queman en codigo: el modulo `tournament` las lee de la
// configuracion del torneo y las entrega por esta interfaz.
type Rules struct {
	// MaxTeams es el numero maximo de equipos del torneo.
	MaxTeams int
	// MaxPlayers es el numero maximo de jugadores por equipo.
	MaxPlayers int
	// MinPlayers es el numero minimo de jugadores por equipo.
	MinPlayers int
	// RegistrationDeadlineUTC es el instante limite para tocar la plantilla.
	RegistrationDeadlineUTC time.Time
}

// TournamentRulesProvider entrega las reglas de un torneo.
//
// Lo implementara el modulo `tournament`; aqui solo se define el contrato
// minimo ("consumer owns the interface").
type TournamentRulesProvider interface {
	// GetRules devuelve las reglas vigentes del torneo.
	GetRules(ctx context.Context, tournamentID string) (Rules, error)
}

// CaptainTokenIssuer emite el JWT de sesion del capitan.
//
// Lo implementara el modulo `auth` (que ya emite los demas tokens); este
// paquete define la interfaz minima y NO la implementa.
type CaptainTokenIssuer interface {
	// IssueCaptainToken emite un JWT con rol CAPTAIN ligado a teamID y
	// tournamentID.
	IssueCaptainToken(ctx context.Context, teamID, tournamentID string) (string, error)
}

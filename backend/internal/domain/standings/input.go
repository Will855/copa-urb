package standings

import "time"

// TournamentInput son los parametros configurables del torneo.
//
// Tiebreakers es la lista ORDENADA de criterios de desempate tal y como la
// define la configuracion del torneo: el motor nunca la reordena ni la
// completa con valores por defecto (salvo el desempate alfabetico final,
// que siempre cierra la lista).
type TournamentInput struct {
	ID                    string
	Slug                  string
	Name                  string
	Tiebreakers           []string
	YellowCardsSuspension int
}

// TeamInput identifica un equipo participante del torneo.
type TeamInput struct {
	ID   string
	Name string
}

// MatchInput es un partido del torneo.
//
// MVPPlayerID es el jugador apuntado como MVP por la mesa tecnica; alimenta
// el premio MVP del Torneo.
type MatchInput struct {
	ID          string
	HomeTeamID  string
	AwayTeamID  string
	HomeScore   int
	AwayScore   int
	Status      string
	ScheduledAt time.Time
	MVPPlayerID string
}

// EventInput es un evento de mesa.
//
// VoidedAtUTC != nil significa que el evento fue anulado logicamente (undo)
// y por tanto NO cuenta para tarjetas, fair play ni goles.
type EventInput struct {
	ID          string
	MatchID     string
	Type        string
	TeamID      string
	PlayerID    string
	VoidedAtUTC *time.Time
}

// PlayerInput es un jugador de la plantilla del torneo.
type PlayerInput struct {
	ID           string
	TeamID       string
	FullName     string
	JerseyNumber int
	IsGoalkeeper bool
	IsCaptain    bool
}

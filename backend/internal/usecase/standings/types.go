// Package standings orquesta el calculo de la tabla de posiciones, el
// directorio oficial de jugadores y el cuadro de honor.
//
// El nucleo de calculo vive en internal/domain/standings (puro); este paquete
// solo trae los datos crudos del repositorio, los cachea y aplica las
// reglas de cache/invalidador.
package standings

import "time"

// Tournament es la configuracion del torneo tal y como la expone la BD.
//
// Tiebreakers y YellowCardsSuspension son parametros configurables: nunca
// se asumen en el codigo.
type Tournament struct {
	ID                    string
	Slug                  string
	Name                  string
	Tiebreakers           []string
	YellowCardsSuspension int
}

// Team es un equipo participating del torneo.
type Team struct {
	ID   string
	Name string
}

// Match es un partido del torneo con su marcador y su MVP.
type Match struct {
	ID          string
	HomeTeamID  string
	AwayTeamID  string
	HomeScore   int
	AwayScore   int
	Status      string
	ScheduledAt time.Time
	MVPPlayerID string
}

// MatchEvent es un evento de mesa.
//
// VoidedAtUTC != nil significa evento anulado: no computa.
type MatchEvent struct {
	ID          string
	MatchID     string
	Type        string
	TeamID      string
	PlayerID    string
	VoidedAtUTC *time.Time
}

// Player es un jugador de la plantilla del torneo.
type Player struct {
	ID           string
	TeamID       string
	FullName     string
	JerseyNumber int
	IsGoalkeeper bool
	IsCaptain    bool
}

// PlayerEvent es un evento de mesa atribuido a un jugador.
//
// Trae los campos de tiempo (periodo, minuto y milisegundos) que el reporte
// necesita y que la vista de estadisticas no usa.
type PlayerEvent struct {
	ID                string
	MatchID           string
	PlayerID          string
	Type              string
	Period            int
	MatchMinute       int
	ElapsedMSInPeriod int64
	VoidedAtUTC       *time.Time
}

// Package fixture modela el calendario de partidos de un torneo: la entidad
// Match, la maquina de estados del partido, el generador round-robin y las
// validaciones de emparejamiento.
//
// El paquete es puro: no importa adapters, ni platform, ni drivers de base
// de datos. Todo el tiempo llega por parametro.
package fixture

import "time"

// Fases del torneo en las que puede caer un partido.
const (
	PhaseRegular  = "REGULAR"
	PhaseKnockout = "KNOCKOUT"
)

// MaxPhaseLength es la longitud maxima admitida para el nombre de una fase.
const MaxPhaseLength = 32

// Tipos de evento de mesa. ADMIN_OVERRIDE es la auditoria del Admin.
const (
	EventTypeGoal          = "GOAL"
	EventTypeYellow        = "YELLOW"
	EventTypeRed           = "RED"
	EventTypeFoul          = "FOUL"
	EventTypeTimeout       = "TIMEOUT"
	EventTypePeriodSwitch  = "PERIOD_SWITCH"
	EventTypeAdminOverride = "ADMIN_OVERRIDE"
)

// Match es la entidad del partido. Refleja 1:1 la tabla `matches`.
//
// El reloj se modela con el patron de transiciones de estado
// (ClockIsRunning + ClockStartedAtUTC + ClockAccumulatedMS), nunca con un
// contador de ticks: el valor acumulado se recalcula a partir del instante
// de arranque cuando el reloj se detiene.
type Match struct {
	ID                     string
	TournamentID           string
	Phase                  string
	ScheduledAtUTC         time.Time
	Status                 Status
	HomeTeamID             string
	AwayTeamID             string
	HomeScore              int
	AwayScore              int
	HomeFoulsPeriod        int
	AwayFoulsPeriod        int
	HomeTimeoutsPeriod     int
	AwayTimeoutsPeriod     int
	MVPPlayerID            *string
	ClockPeriod            int
	ClockIsRunning         bool
	ClockStartedAtUTC      *time.Time
	ClockAccumulatedMS     int64
	StateVersion           int64
	ClockOperatorDeviceID  *string
	EventsOperatorDeviceID *string
	CreatedAtUTC           time.Time
	UpdatedAtUTC           time.Time
}

// TeamRef es el dato minimo de un equipo necesario para validar un
// emparejamiento: su id y el torneo al que pertenece.
type TeamRef struct {
	ID           string
	TournamentID string
}

// MatchEvent es una entrada de la linea de tiempo del partido.
type MatchEvent struct {
	ID                string
	TournamentID      string
	MatchID           string
	EventType         string
	TeamID            *string
	PlayerID          *string
	Period            int
	MatchMinute       int
	ElapsedMSInPeriod int64
	Metadata          map[string]any
	RecordedByUserID  *string
	DeviceID          *string
	OccurredAtUTC     time.Time
	VoidedAtUTC       *time.Time
}

// MatchDetail agrupa el partido con su linea de tiempo de eventos.
type MatchDetail struct {
	Match  Match
	Events []MatchEvent
}

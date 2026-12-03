// Package match contiene las reglas puras del partido en vivo: maquina de
// estados, reloj autoritativo, eventos de acta y minuto oficial.
//
// El paquete no importa infraestructura: solo shared/contract. El tiempo
// llega siempre como parametro explicito (nunca time.Now dentro).
package match

import "time"

// Status es el estado del partido dentro de la maquina de estados.
type Status string

const (
	StatusScheduled Status = "SCHEDULED"
	StatusLive      Status = "LIVE"
	StatusFinished  Status = "FINISHED"
)

// EventType son los eventos de acta que la mesa tecnica puede registrar.
type EventType string

const (
	EventGoal          EventType = "GOAL"
	EventYellow        EventType = "YELLOW"
	EventRed           EventType = "RED"
	EventFoul          EventType = "FOUL"
	EventTimeout       EventType = "TIMEOUT"
	EventPeriodSwitch  EventType = "PERIOD_SWITCH"
	EventAdminOverride EventType = "ADMIN_OVERRIDE"
)

// ClockType define si el reloj corre continuo o se detiene por faltas.
type ClockType string

const (
	ClockRunning  ClockType = "RUNNING"
	ClockStoppage ClockType = "STOPPAGE"
)

// ClockState es el estado del reloj autoritativo.
//
// No es un contador de ticks: solo transiciones. El tiempo transcurrido se
// deriva de (accumulated_ms + now - started_at_utc) cuando esta corriendo.
type ClockState struct {
	Period        int
	IsRunning     bool
	StartedAtUTC  *time.Time
	AccumulatedMS int64
}

// Match es la entidad raiz del partido que la mesa tecnica controla.
type Match struct {
	ID           string
	TournamentID string
	Phase        string

	Status Status

	HomeTeamID string
	AwayTeamID string

	HomeScore int
	AwayScore int

	HomeFoulsPeriod    int
	AwayFoulsPeriod    int
	HomeTimeoutsPeriod int
	AwayTimeoutsPeriod int

	MVPPlayerID string

	Clock        ClockState
	StateVersion int64

	// Dispositivos que han reclamado cada rol de la mesa tecnica.
	ClockOperatorDeviceID  string
	EventsOperatorDeviceID string
}

// MatchEvent es un evento del acta. Se anula logicamente (voided_at_utc)
// para conservar el rastro historico.
type MatchEvent struct {
	ID           string
	TournamentID string
	MatchID      string

	Type     EventType
	TeamID   string
	PlayerID string

	Period            int
	MatchMinute       int
	ElapsedMSInPeriod int64
	Metadata          map[string]any

	ClientMutationID  string
	DeviceID          string
	RecordedByUserID  string
	OccurredAtUTC     time.Time
	VoidedAtUTC       *time.Time
}

// IsVoided indica si el evento fue anulado logicamente.
func (e MatchEvent) IsVoided() bool { return e.VoidedAtUTC != nil }

// IsHomeTeam indica si el equipo es el local del partido.
func (m *Match) IsHomeTeam(teamID string) bool { return teamID != "" && teamID == m.HomeTeamID }

// IsAwayTeam indica si el equipo es el visitante del partido.
func (m *Match) IsAwayTeam(teamID string) bool { return teamID != "" && teamID == m.AwayTeamID }

// Participa indica si el equipo juega ese partido.
func (m *Match) Participa(teamID string) bool { return m.IsHomeTeam(teamID) || m.IsAwayTeam(teamID) }

// ScoreOf devuelve el marcador del equipo (0 si no participa).
func (m *Match) ScoreOf(teamID string) int {
	switch {
	case m.IsHomeTeam(teamID):
		return m.HomeScore
	case m.IsAwayTeam(teamID):
		return m.AwayScore
	}
	return 0
}

// FoulsOf devuelve las faltas acumuladas del equipo en el periodo actual.
func (m *Match) FoulsOf(teamID string) int {
	switch {
	case m.IsHomeTeam(teamID):
		return m.HomeFoulsPeriod
	case m.IsAwayTeam(teamID):
		return m.AwayFoulsPeriod
	}
	return 0
}

// TimeoutsOf devuelve los timeouts usados por el equipo en el periodo actual.
func (m *Match) TimeoutsOf(teamID string) int {
	switch {
	case m.IsHomeTeam(teamID):
		return m.HomeTimeoutsPeriod
	case m.IsAwayTeam(teamID):
		return m.AwayTimeoutsPeriod
	}
	return 0
}

// incrementScore suma un gol al equipo indicado.
func (m *Match) incrementScore(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		m.HomeScore++
	case m.IsAwayTeam(teamID):
		m.AwayScore++
	}
}

// incrementFouls suma una falta acumulada del equipo en el periodo.
func (m *Match) incrementFouls(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		m.HomeFoulsPeriod++
	case m.IsAwayTeam(teamID):
		m.AwayFoulsPeriod++
	}
}

// incrementTimeouts suma un timeout usado por el equipo en el periodo.
func (m *Match) incrementTimeouts(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		m.HomeTimeoutsPeriod++
	case m.IsAwayTeam(teamID):
		m.AwayTimeoutsPeriod++
	}
}

// decrementScore revierte un gol (usado por el UNDO).
func (m *Match) decrementScore(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		if m.HomeScore > 0 {
			m.HomeScore--
		}
	case m.IsAwayTeam(teamID):
		if m.AwayScore > 0 {
			m.AwayScore--
		}
	}
}

// decrementFouls revierte una falta acumulada (usado por el UNDO).
func (m *Match) decrementFouls(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		if m.HomeFoulsPeriod > 0 {
			m.HomeFoulsPeriod--
		}
	case m.IsAwayTeam(teamID):
		if m.AwayFoulsPeriod > 0 {
			m.AwayFoulsPeriod--
		}
	}
}

// decrementTimeouts revierte un timeout (usado por el UNDO).
func (m *Match) decrementTimeouts(teamID string) {
	switch {
	case m.IsHomeTeam(teamID):
		if m.HomeTimeoutsPeriod > 0 {
			m.HomeTimeoutsPeriod--
		}
	case m.IsAwayTeam(teamID):
		if m.AwayTimeoutsPeriod > 0 {
			m.AwayTimeoutsPeriod--
		}
	}
}

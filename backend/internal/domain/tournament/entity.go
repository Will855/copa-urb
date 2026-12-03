// Package tournament modela la configuracion maestra de un torneo.
//
// Principio critico: ninguna regla de juego vive en el codigo. Todo lo que
// define como se juega un torneo (duracion de los tiempos, limite de faltas,
// tarjetas, orden de desempates) vive en la configuracion persistida de la
// entidad Tournament y es leido por los demas modulos (mesa, standings).
package tournament

import "time"

// Status es el ciclo de vida de un torneo.
type Status string

const (
	StatusDraft      Status = "DRAFT"
	StatusOpen       Status = "OPEN"
	StatusInProgress Status = "IN_PROGRESS"
	StatusFinished   Status = "FINISHED"
)

// Valid indica si el estado pertenece al catalogo del dominio.
func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusOpen, StatusInProgress, StatusFinished:
		return true
	}
	return false
}

// String implementa fmt.Stringer.
func (s Status) String() string { return string(s) }

// ClockType define como corre el cronometro de un partido.
type ClockType string

const (
	// ClockTypeRunning detiene el reloj durante cada jugada.
	ClockTypeRunning ClockType = "RUNNING"
	// ClockTypeStoppage detiene el reloj en las acciones de mesa tecnica.
	ClockTypeStoppage ClockType = "STOPPAGE"
)

// Valid indica si el tipo de reloj pertenece al catalogo del dominio.
func (c ClockType) Valid() bool {
	switch c {
	case ClockTypeRunning, ClockTypeStoppage:
		return true
	}
	return false
}

// String implementa fmt.Stringer.
func (c ClockType) String() string { return string(c) }

// Tournament es la configuracion maestra de una copa.
//
// Es la unica fuente de verdad de las reglas: el resto de modulos la leen
// en lugar de constants propias.
type Tournament struct {
	ID                      string
	Slug                    string
	Name                    string
	Status                  Status
	CreatedByUserID         string
	MaxTeams                int
	MinPlayers              int
	MaxPlayers              int
	RegistrationDeadlineUTC time.Time
	HalfDurationMinutes     int
	ClockType               ClockType
	TimeoutsPerHalf         int
	AccumulatedFoulsLimit   int
	YellowCardsSuspension   int
	RedCardPenaltyMinutes   int
	Tiebreakers             []string
	CreatedAtUTC            time.Time
	UpdatedAtUTC            time.Time
}

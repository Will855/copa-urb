package fixture

import (
	"context"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
)

// Repository es la interfaz de persistencia del modulo fixture.
//
// La define el consumidor (este caso de uso) para no depender del adaptador
// de Postgres: cualquier implementacion (BD real, fake de test) sirve.
type Repository interface {
	// InsertMatch inserta un partido y devuelve su identificador asignado.
	InsertMatch(ctx context.Context, m domain.Match) (string, error)

	// InsertMatches inserta varios partidos en la misma transaccion actual.
	InsertMatches(ctx context.Context, ms []domain.Match) ([]string, error)

	// GetMatch devuelve el partido por identificador.
	GetMatch(ctx context.Context, matchID string) (domain.Match, error)

	// GetMatchForUpdate devuelve el partido bloqueando la fila (SELECT ... FOR UPDATE).
	GetMatchForUpdate(ctx context.Context, matchID string) (domain.Match, error)

	// UpdateMatch persiste los cambios de un partido.
	UpdateMatch(ctx context.Context, m domain.Match) error

	// ListMatches devuelve el calendario de un torneo con filtros opcionales.
	ListMatches(ctx context.Context, q MatchQuery) ([]domain.Match, error)

	// ListMatchEvents devuelve la linea de tiempo de eventos de un partido.
	ListMatchEvents(ctx context.Context, matchID string) ([]domain.MatchEvent, error)

	// ListExistingPairs devuelve los pares local/visitante ya jugados en una fase.
	ListExistingPairs(ctx context.Context, tournamentID, phase string) ([]domain.Pair, error)

	// ListTournamentTeamIDs devuelve los equipos inscritos en un torneo.
	ListTournamentTeamIDs(ctx context.Context, tournamentID string) ([]string, error)

	// TeamTournamentID devuelve el torneo al que pertenece un equipo.
	// Devuelve ErrTeamNotFound si el equipo no existe.
	TeamTournamentID(ctx context.Context, teamID string) (string, error)

	// AppendEvent registra un evento en la linea de tiempo del partido.
	AppendEvent(ctx context.Context, ev domain.MatchEvent) (string, error)
}

// MatchQuery son los filtros del calendario de un torneo.
type MatchQuery struct {
	TournamentID string
	Status       string
	From         *time.Time
	To           *time.Time
	Limit        int
	Offset       int
}

// CreateMatchCommand es la entrada de la creacion manual de un partido.
type CreateMatchCommand struct {
	TournamentID   string
	Phase          string
	ScheduledAtUTC time.Time
	HomeTeamID     string
	AwayTeamID     string
}

// RoundRobinCommand es la entrada de la generacion del calendario todos
// contra todos de una fase regular.
type RoundRobinCommand struct {
	TournamentID string
	Phase        string
	// StartsAtUTC es la fecha base del primer partido generado.
	StartsAtUTC time.Time
	// RoundIntervalMinutes separa en el tiempo dos rondas consecutivas.
	RoundIntervalMinutes int
	// TeamIDs acota la generacion a un subconjunto de equipos (opcional).
	TeamIDs []string
}

// OverrideCommand describe las correcciones administrativas de un acta.
//
// Los punteros permiten distinguir "no tocar" de "poner a cero".
type OverrideCommand struct {
	HomeScore *int
	AwayScore *int
	Status    *domain.Status
	Reason    string
}

// RoundRobinResult informa de lo generado por una invocacion de round-robin.
type RoundRobinResult struct {
	Phase    string
	Created  int
	MatchIDs []string
}

// DetailProvider expone el detalle de un partido con su linea de tiempo.
//
// Lo implementa este caso de uso; el modulo publico lo consume a traves de
// su propia interfaz (patron "consumer owns the interface").
type DetailProvider interface {
	GetMatchDetail(ctx context.Context, matchID string) (domain.MatchDetail, error)
	GetMatchDetailForTournament(ctx context.Context, tournamentID, matchID string) (domain.MatchDetail, error)
}

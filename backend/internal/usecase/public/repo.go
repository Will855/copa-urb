// Package public orquesta el agregado de portada (GET /home) y la hora
// autoritativa del servidor (GET /time).
//
// Es un modulo de solo lectura: define su propio puerto minimo para leer
// partidos en vivo, torneos activos y noticias publicadas, sin depender de
// los repositorios de otros modulos.
package public

import (
	"context"
	"time"
)

// TeamRef identifica a un equipo dentro de un partido en vivo.
type TeamRef struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Urbanization string `json:"urbanization"`
	ColorHex     string `json:"colorHex"`
}

// LiveMatch es un partido en curso con el estado del cronometro.
//
// Los campos del reloj se transportan en forma cruda (acumulado + instante
// de arranque) porque el calculo del tiempo transcurrido depende del reloj
// autoritativo, que solo existe en el caso de uso.
type LiveMatch struct {
	MatchID             string
	TournamentID        string
	TournamentSlug      string
	TournamentName      string
	HomeTeam            TeamRef
	AwayTeam            TeamRef
	HomeScore           int
	AwayScore           int
	ClockPeriod         int
	ClockIsRunning      bool
	ClockStartedAtUTC   *time.Time
	ClockAccumulatedMS  int64
	HalfDurationMinutes int
}

// ActiveTournament es un torneo abierto o en curso con sus accesos directos.
type ActiveTournament struct {
	ID                      string
	Slug                    string
	Name                    string
	Status                  string
	MaxTeams                int
	RegisteredTeams         int
	RegistrationDeadlineUTC time.Time
	FirstMatchAtUTC         *time.Time
}

// FreeSlots calcula las plazas libres de inscripcion.
func (t ActiveTournament) FreeSlots() int {
	free := t.MaxTeams - t.RegisteredTeams
	if free < 0 {
		return 0
	}
	return free
}

// Repository es el puerto de lectura del agregado de portada.
//
// Implementado por internal/adapters/postgres/news.
type Repository interface {
	// LiveMatches devuelve los partidos en curso de todos los torneos.
	LiveMatches(ctx context.Context, limit int) ([]LiveMatch, error)
	// ActiveTournaments devuelve los torneos OPEN o IN_PROGRESS.
	ActiveTournaments(ctx context.Context, limit int) ([]ActiveTournament, error)
	// LatestPublishedNews devuelve las noticias publicadas mas recientes,
	// ordenadas por is_pinned DESC, published_at_utc DESC.
	LatestPublishedNews(ctx context.Context, limit int) ([]NewsItem, error)
}

// NewsItem es la vista minima de una noticia usada por el agregado.
type NewsItem struct {
	ID             string
	TournamentID   *string
	Title          string
	Slug           string
	Category       string
	Summary        string
	IsPinned       bool
	PublishedAtUTC time.Time
}

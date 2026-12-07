package standings

import "context"

// Repository es la interfaz de lectura que necesita el modulo.
//
// La define el consumidor (regla "consumer owns the interface"): el
// adaptador de postgres la implementa sin que este paquete dependa de el.
type Repository interface {
	// TournamentBySlug devuelve el torneo por su slug publico.
	TournamentBySlug(ctx context.Context, slug string) (Tournament, error)
	// Teams devuelve los equipos del torneo.
	Teams(ctx context.Context, tournamentID string) ([]Team, error)
	// Matches devuelve los partidos del torneo con su marcador y estado.
	Matches(ctx context.Context, tournamentID string) ([]Match, error)
	// MatchEvents devuelve los eventos de mesa del torneo.
	MatchEvents(ctx context.Context, tournamentID string) ([]MatchEvent, error)
	// Players devuelve la plantilla del torneo.
	Players(ctx context.Context, tournamentID string) ([]Player, error)
	// PlayerEvents devuelve los eventos de mesa de un jugador, anulados
	// incluidos: el reporte de la ficha muestra el rastro del "deshacer".
	PlayerEvents(ctx context.Context, tournamentID, playerID string) ([]PlayerEvent, error)
}

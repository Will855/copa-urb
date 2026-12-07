package fixture

import (
	"context"

	"github.com/go-chi/chi/v5"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	tournamentdomain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	standingsuc "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// CacheControl es el encabezado de cache de las vistas publicas del
// calendario.
//
// La ventana es corta porque el marcador cambia con cada gol; el
// stale-while-revalidate evita esperas visibles mientras se refresca.
const CacheControl = "public, max-age=3, stale-while-revalidate=10"

// MatchService es la parte del caso de uso de fixture que consume el handler.
//
// La define el consumidor (patron "consumer owns the interface"): el handler
// no depende de la implementacion concreta.
type MatchService interface {
	ListMatches(ctx context.Context, q uc.MatchQuery) ([]domain.Match, error)
	GetMatchDetailForTournament(ctx context.Context, tournamentID, matchID string) (domain.MatchDetail, error)
}

// TournamentResolver resuelve el slug publico a la entidad del torneo.
type TournamentResolver interface {
	GetBySlug(ctx context.Context, slug string) (*tournamentdomain.Tournament, error)
}

// TeamDirectory expone el directorio de equipos del torneo con su nombre.
type TeamDirectory interface {
	GetStandings(ctx context.Context, slug string) (*standingsuc.StandingsResult, error)
}

// Deps son las dependencias del handler del calendario publico.
type Deps struct {
	// Matches es el caso de uso del calendario (obligatorio).
	Matches MatchService
	// Tournaments resuelve el slug del torneo (obligatorio).
	Tournaments TournamentResolver
	// Teams aporta los nombres de equipo del torneo (obligatorio).
	Teams TeamDirectory
}

// Handler expone las vistas publicas del calendario de partidos.
type Handler struct {
	matches     MatchService
	tournaments TournamentResolver
	teams       TeamDirectory
}

// NewHandler crea el handler del calendario publico.
func NewHandler(deps Deps) *Handler {
	return &Handler{
		matches:     deps.Matches,
		tournaments: deps.Tournaments,
		teams:       deps.Teams,
	}
}

// RegisterRoutes monta las vistas publicas del calendario.
//
// Se registran bajo el prefijo /api/v1, por lo que las rutas son relativas:
// /tournaments/{slug}/matches y /tournaments/{slug}/matches/{matchId}.
// No requieren autenticacion: son las vistas del portal publico.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Get("/tournaments/{slug}/matches", h.ListMatches)
	r.Get("/tournaments/{slug}/matches/{matchId}", h.GetMatchDetail)
}

// invalidSlug construye el error de slug ausente.
func invalidSlug() *contract.AppError {
	return contract.Validation("falta el slug del torneo", map[string]any{
		"field": "slug",
	})
}

// invalidMatchID construye el error de identificador de partido ausente.
func invalidMatchID() *contract.AppError {
	return contract.Validation("falta el identificador del partido", map[string]any{
		"field": "matchId",
	})
}

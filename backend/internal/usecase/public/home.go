package public

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Clave y TTL de la cache del agregado de portada.
//
// TTL corto (10 s): el Home debe reflejar los partidos en vivo casi en
// tiempo real sin castigar la base de datos con peticiones simultaneas.
const (
	HomeCacheKey = "public:home:v1"
	HomeCacheTTL = 10
)

// Limites de cada seccion del agregado.
const (
	LiveMatchLimit        = 10
	ActiveTournamentLimit = 6
	LatestNewsLimit       = 8
)

// TournamentView es la vista compacta de un torneo para la portada.
type TournamentView struct {
	ID                      string     `json:"id"`
	Slug                    string     `json:"slug"`
	Name                    string     `json:"name"`
	Status                  string     `json:"status"`
	StatusLabel             string     `json:"statusLabel"`
	RegisteredTeams         int        `json:"registeredTeams"`
	MaxTeams                int        `json:"maxTeams"`
	FreeSlots               int        `json:"freeSlots"`
	RegistrationDeadlineUTC time.Time  `json:"registrationDeadlineUtc"`
	StartsAtUTC             *time.Time `json:"startsAtUtc,omitempty"`
}

// ClockView describe el cronometro de un partido en vivo.
type ClockView struct {
	IsRunning bool   `json:"isRunning"`
	ElapsedMS int64  `json:"elapsedMs"`
	Display   string `json:"display"`
	Minute    int    `json:"minute"`
}

// MatchView es la vista de un partido en vivo para la portada.
type MatchView struct {
	MatchID      string         `json:"matchId"`
	TournamentID string         `json:"tournamentId"`
	Tournament   TournamentView `json:"tournament"`
	HomeTeam     TeamRef        `json:"homeTeam"`
	AwayTeam     TeamRef        `json:"awayTeam"`
	HomeScore    int            `json:"homeScore"`
	AwayScore    int            `json:"awayScore"`
	Period       int            `json:"period"`
	PeriodLabel  string         `json:"periodLabel"`
	Clock        ClockView      `json:"clock"`
}

// NewsView es la vista compacta de una noticia para la portada.
type NewsView struct {
	ID             string    `json:"id"`
	TournamentID   *string   `json:"tournamentId,omitempty"`
	Title          string    `json:"title"`
	Slug           string    `json:"slug"`
	Category       string    `json:"category"`
	Summary        string    `json:"summary"`
	IsPinned       bool      `json:"isPinned"`
	PublishedAtUTC time.Time `json:"publishedAtUtc"`
}

// Home es el agregado de portada completo.
//
// Refleja el wireframe "Portal Home" (docs/03 §8.1): partidos en vivo,
// torneos activos/proximos y ultimas noticias.
type Home struct {
	LiveMatches    []MatchView      `json:"liveMatches"`
	Tournaments    []TournamentView `json:"tournaments"`
	News           []NewsView       `json:"news"`
	GeneratedAtUTC time.Time        `json:"generatedAtUtc"`
}

// Service orquesta el agregado de portada y la hora del servidor.
type Service struct {
	repo  Repository
	cache ports.Cache
	clock clock.Clock
}

// NewService crea el caso de uso publico.
func NewService(repo Repository, cache ports.Cache, clk clock.Clock) *Service {
	return &Service{repo: repo, cache: cache, clock: clk}
}

// GetHome devuelve el agregado de portada.
//
// Se sirve desde cache cuando hay una entrada valida; en caso contrario se
// reconstruye desde la base de datos y se cachea. Un fallo de cache nunca
// impide servir la respuesta: degrada a lectura directa.
func (s *Service) GetHome(ctx context.Context) (Home, error) {
	if home, ok := s.fromCache(ctx); ok {
		return home, nil
	}

	home, err := s.buildHome(ctx)
	if err != nil {
		return Home{}, err
	}

	s.toCache(ctx, home)
	return home, nil
}

// buildHome reconstruye el agregado consultando la base de datos.
func (s *Service) buildHome(ctx context.Context) (Home, error) {
	matches, err := s.repo.LiveMatches(ctx, LiveMatchLimit)
	if err != nil {
		return Home{}, fmt.Errorf("public: no se pudieron leer los partidos en vivo: %w", err)
	}

	tournaments, err := s.repo.ActiveTournaments(ctx, ActiveTournamentLimit)
	if err != nil {
		return Home{}, fmt.Errorf("public: no se pudieron leer los torneos activos: %w", err)
	}

	news, err := s.repo.LatestPublishedNews(ctx, LatestNewsLimit)
	if err != nil {
		return Home{}, fmt.Errorf("public: no se pudieron leer las noticias: %w", err)
	}

	now := s.clock.NowUTC()

	home := Home{
		LiveMatches:    make([]MatchView, 0, len(matches)),
		Tournaments:    make([]TournamentView, 0, len(tournaments)),
		News:           make([]NewsView, 0, len(news)),
		GeneratedAtUTC: now,
	}

	for _, m := range matches {
		home.LiveMatches = append(home.LiveMatches, s.toMatchView(m, now))
	}
	for _, t := range tournaments {
		home.Tournaments = append(home.Tournaments, toTournamentView(t))
	}
	for _, n := range news {
		home.News = append(home.News, NewsView{
			ID:             n.ID,
			TournamentID:   n.TournamentID,
			Title:          n.Title,
			Slug:           n.Slug,
			Category:       n.Category,
			Summary:        n.Summary,
			IsPinned:       n.IsPinned,
			PublishedAtUTC: n.PublishedAtUTC,
		})
	}

	return home, nil
}

// cachedHome es la forma serializada del agregado.
//
// No incluye generatedAtUtc: esa marca de tiempo se recalcula en cada
// respuesta para que el cliente pueda medir la frescura real del dato
// aunque la carga venga de cache.
type cachedHome struct {
	LiveMatches []MatchView      `json:"liveMatches"`
	Tournaments []TournamentView `json:"tournaments"`
	News        []NewsView       `json:"news"`
}

// fromCache intenta servir el agregado desde la cache de Redis.
func (s *Service) fromCache(ctx context.Context) (Home, bool) {
	if s.cache == nil {
		return Home{}, false
	}
	raw, err := s.cache.Get(ctx, HomeCacheKey)
	if err != nil || len(raw) == 0 {
		return Home{}, false
	}
	var cached cachedHome
	if err := json.Unmarshal(raw, &cached); err != nil {
		return Home{}, false
	}
	return Home{
		LiveMatches:    cached.LiveMatches,
		Tournaments:    cached.Tournaments,
		News:           cached.News,
		GeneratedAtUTC: s.clock.NowUTC(),
	}, true
}

// toCache guarda el agregado con TTL corto.
func (s *Service) toCache(ctx context.Context, home Home) {
	if s.cache == nil {
		return
	}
	raw, err := json.Marshal(cachedHome{
		LiveMatches: home.LiveMatches,
		Tournaments: home.Tournaments,
		News:        home.News,
	})
	if err != nil {
		return
	}
	_ = s.cache.Set(ctx, HomeCacheKey, raw, HomeCacheTTL)
}

// InvalidateCache descarta el agregado cacheado.
func (s *Service) InvalidateCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Delete(ctx, HomeCacheKey)
}

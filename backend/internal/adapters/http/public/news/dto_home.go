package news

import (
	"strconv"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// HomeResponse es el agregado de portada.
//
// Refleja el wireframe "Portal Home" (docs/03 §8.1) en tres secciones:
// EN VIVO AHORA, PROXIMOS TORNEOS Y ACTIVOS, NOTICIAS Y COMUNICADOS.
type HomeResponse struct {
	LiveMatches    []LiveMatchResponse  `json:"liveMatches"`
	Tournaments    []TournamentResponse `json:"tournaments"`
	News           []HomeNewsResponse   `json:"news"`
	GeneratedAtUTC time.Time            `json:"generatedAtUtc"`
}

// LiveMatchResponse es un partido en curso con su cronometro.
//
// El texto de "scoreLabel" reproduce la linea del hero:
// "[● EN VIVO] Copa 2026 • 1° Tiempo 08:12 • Los Olivos 2 - 1 Pinar".
type LiveMatchResponse struct {
	MatchID      string          `json:"matchId"`
	TournamentID string          `json:"tournamentId"`
	Tournament   TournamentBrief `json:"tournament"`
	HomeTeam     TeamResponse    `json:"homeTeam"`
	AwayTeam     TeamResponse    `json:"awayTeam"`
	HomeScore    int             `json:"homeScore"`
	AwayScore    int             `json:"awayScore"`
	Period       int             `json:"period"`
	PeriodLabel  string          `json:"periodLabel"`
	Clock        ClockResponse   `json:"clock"`
	ScoreLabel   string          `json:"scoreLabel"`
}

// TournamentBrief es la referencia minima a un torneo dentro de un
// partido en vivo: la tarjeta del torneo lleva los datos de inscripcion.
type TournamentBrief struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// TeamResponse identifica a un equipo en la portada.
type TeamResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Urbanization string `json:"urbanization"`
	ColorHex     string `json:"colorHex"`
}

// ClockResponse es el estado del cronometro del partido en vivo.
type ClockResponse struct {
	IsRunning bool   `json:"isRunning"`
	ElapsedMS int64  `json:"elapsedMs"`
	Display   string `json:"display"`
	Minute    int    `json:"minute"`
}

// TournamentResponse es un torneo activo o proximo con sus accesos directos.
type TournamentResponse struct {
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

// HomeNewsResponse es una noticia resumida para la portada.
type HomeNewsResponse struct {
	ID             string    `json:"id"`
	TournamentID   *string   `json:"tournamentId,omitempty"`
	Title          string    `json:"title"`
	Slug           string    `json:"slug"`
	Category       string    `json:"category"`
	Summary        string    `json:"summary"`
	IsPinned       bool      `json:"isPinned"`
	PublishedAtUTC time.Time `json:"publishedAtUtc"`
}

// TimeResponse es la hora autoritativa del servidor.
//
// El frontend la usa para calcular el clock skew del cronometro.
type TimeResponse struct {
	ServerTimeUTC time.Time `json:"server_time_utc"`
	UnixMS        int64     `json:"unix_ms"`
}

// toHomeResponse mapea el agregado del caso de uso al DTO de salida.
func toHomeResponse(home public.Home) HomeResponse {
	out := HomeResponse{
		LiveMatches:    make([]LiveMatchResponse, 0, len(home.LiveMatches)),
		Tournaments:    make([]TournamentResponse, 0, len(home.Tournaments)),
		News:           make([]HomeNewsResponse, 0, len(home.News)),
		GeneratedAtUTC: home.GeneratedAtUTC,
	}

	for _, m := range home.LiveMatches {
		out.LiveMatches = append(out.LiveMatches, LiveMatchResponse{
			MatchID:      m.MatchID,
			TournamentID: m.TournamentID,
			Tournament: TournamentBrief{
				ID:   m.Tournament.ID,
				Slug: m.Tournament.Slug,
				Name: m.Tournament.Name,
			},
			HomeTeam:    toTeamResponse(m.HomeTeam),
			AwayTeam:    toTeamResponse(m.AwayTeam),
			HomeScore:   m.HomeScore,
			AwayScore:   m.AwayScore,
			Period:      m.Period,
			PeriodLabel: m.PeriodLabel,
			Clock: ClockResponse{
				IsRunning: m.Clock.IsRunning,
				ElapsedMS: m.Clock.ElapsedMS,
				Display:   m.Clock.Display,
				Minute:    m.Clock.Minute,
			},
			ScoreLabel: scoreLabel(m),
		})
	}

	for _, t := range home.Tournaments {
		out.Tournaments = append(out.Tournaments, toTournamentResponse(t))
	}

	for _, n := range home.News {
		out.News = append(out.News, HomeNewsResponse{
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

	return out
}

// toTournamentResponse mapea la vista de torneo.
func toTournamentResponse(t public.TournamentView) TournamentResponse {
	return TournamentResponse{
		ID:                      t.ID,
		Slug:                    t.Slug,
		Name:                    t.Name,
		Status:                  t.Status,
		StatusLabel:             t.StatusLabel,
		RegisteredTeams:         t.RegisteredTeams,
		MaxTeams:                t.MaxTeams,
		FreeSlots:               t.FreeSlots,
		RegistrationDeadlineUTC: t.RegistrationDeadlineUTC,
		StartsAtUTC:             t.StartsAtUTC,
	}
}

// toTeamResponse mapea la vista de equipo.
func toTeamResponse(t public.TeamRef) TeamResponse {
	return TeamResponse{
		ID:           t.ID,
		Name:         t.Name,
		Urbanization: t.Urbanization,
		ColorHex:     t.ColorHex,
	}
}

// scoreLabel compone el texto del hero de portada.
func scoreLabel(m public.MatchView) string {
	return m.Tournament.Name + " • " + m.PeriodLabel + " " + m.Clock.Display +
		" • " + m.HomeTeam.Name + " " + strconv.Itoa(m.HomeScore) + " - " + strconv.Itoa(m.AwayScore) + " " + m.AwayTeam.Name
}

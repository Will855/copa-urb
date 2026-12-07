package standings

import "time"

// TeamStats son las estadisticas agregadas de un equipo dentro del torneo.
//
// Se calculan unicamente con partidos LIVE y FINISHED y con eventos no
// anulados.
type TeamStats struct {
	Played         int `json:"played"`
	Won            int `json:"won"`
	Drawn          int `json:"drawn"`
	Lost           int `json:"lost"`
	GoalsFor       int `json:"goalsFor"`
	GoalsAgainst   int `json:"goalsAgainst"`
	GoalDiff       int `json:"goalDiff"`
	Points         int `json:"points"`
	FairPlayPoints int `json:"fairPlayPoints"`
}

// PlayerStats son las estadisticas individuales de un jugador.
//
// MatchesPlayed es el numero de partidos disputado por su equipo: el modelo
// de datos no registra apariciones por jugador, asi que la participacion
// individual no es fiable y se reporta a nivel de equipo.
type PlayerStats struct {
	PlayerID      string `json:"playerId"`
	FullName      string `json:"fullName"`
	TeamID        string `json:"teamId"`
	TeamName      string `json:"teamName"`
	JerseyNumber  int    `json:"jerseyNumber"`
	MatchesPlayed int    `json:"matchesPlayed"`
	Goals         int    `json:"goals"`
	YellowCards   int    `json:"yellowCards"`
	RedCards      int    `json:"redCards"`
	MVPs          int    `json:"mvps"`
	GoalsConceded int    `json:"goalsConceded"`
	IsGoalkeeper  bool   `json:"isGoalkeeper"`
	IsCaptain     bool   `json:"isCaptain"`
	IsSuspended   bool   `json:"isSuspended"`
}

// StandingRow es una fila de la tabla de posiciones, ya ordenada.
type StandingRow struct {
	Position int       `json:"position"`
	TeamID   string    `json:"teamId"`
	TeamName string    `json:"teamName"`
	Stats    TeamStats `json:"stats"`
}

// Award es un premio del cuadro de honor.
//
// Value es la metrica por la que se cuantifica (goles, premios MVP o goles
// encajados) y Detail la version legible para el frontend.
type Award struct {
	Type       string `json:"type"`
	Rank       int    `json:"rank"`
	PlayerID   string `json:"playerId"`
	PlayerName string `json:"playerName"`
	TeamID     string `json:"teamId"`
	TeamName   string `json:"teamName"`
	Value      int    `json:"value"`
	Detail     string `json:"detail"`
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

// PlayerMatchReport es la ficha de un jugador en un partido: como fue, que
// equipos se enfrentaron, el resultado y los eventos que reporto la mesa.
//
// VoidedAtUTC != nil en un evento significa evento anulado: no computa.
type PlayerMatchReport struct {
	MatchID      string
	ScheduledAt  time.Time
	Status       string
	HomeTeamID   string
	HomeTeamName string
	AwayTeamID   string
	AwayTeamName string
	HomeScore    int
	AwayScore    int
	IsMVP        bool
	Events       []PlayerEvent
}

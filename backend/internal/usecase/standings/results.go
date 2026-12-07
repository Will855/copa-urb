package standings

import "github.com/copaurb/futsalpro/backend/internal/domain/standings"

// StandingsResult es la tabla de posiciones ya calculada y ordenada.
//
// Tiebreakers viaja en la respuesta para que el frontend pueda explicar
// como se resolvio cada empate.
type StandingsResult struct {
	TournamentID   string                  `json:"tournamentId"`
	TournamentName string                  `json:"tournamentName"`
	Slug           string                  `json:"slug"`
	Tiebreakers    []string                `json:"tiebreakers"`
	Rows           []standings.StandingRow `json:"rows"`
}

// PlayersResult es el directorio oficial de jugadores con sus estadisticas.
type PlayersResult struct {
	Players []standings.PlayerStats `json:"players"`
	Total   int                     `json:"total"`
	Limit   int                     `json:"limit"`
	Offset  int                     `json:"offset"`
}

// AwardsResult es el cuadro de honor del torneo.
type AwardsResult struct {
	TournamentID      string            `json:"tournamentId"`
	TournamentName    string            `json:"tournamentName"`
	Pichichi          []standings.Award `json:"pichichi"`
	VallaMenosVencida []standings.Award `json:"vallaMenosVencida"`
	MVPTorneo         []standings.Award `json:"mvpTorneo"`
}

// PlayerEventsResult es el reporte de un jugador: lo que la mesa tecnica
// registro de el, partido a partido.
type PlayerEventsResult struct {
	PlayerID string                        `json:"playerId"`
	Matches  []standings.PlayerMatchReport `json:"matches"`
}

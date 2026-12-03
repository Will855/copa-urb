package standings

import "github.com/copaurb/futsalpro/backend/internal/domain/standings"

// StandingsResult es la tabla de posiciones ya calculada y ordenada.
//
// Tiebreakers viaja en la respuesta para que el frontend pueda explicar
// como se resolvio cada empate.
type StandingsResult struct {
	TournamentID   string
	TournamentName string
	Slug           string
	Tiebreakers    []string
	Rows           []standings.StandingRow
}

// PlayersResult es el directorio oficial de jugadores con sus estadisticas.
type PlayersResult struct {
	Players []standings.PlayerStats
	Total   int
	Limit   int
	Offset  int
}

// AwardsResult es el cuadro de honor del torneo.
type AwardsResult struct {
	TournamentID     string
	TournamentName   string
	Pichichi         []standings.Award
	VallaMenosVencida []standings.Award
	MVPTorneo        []standings.Award
}

package standings

import (
	domain "github.com/copaurb/futsalpro/backend/internal/domain/standings"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// StandingRowResponse es una fila de la tabla de posiciones en camelCase.
type StandingRowResponse struct {
	Position       int    `json:"position"`
	TeamID         string `json:"teamId"`
	TeamName       string `json:"teamName"`
	Played         int    `json:"played"`
	Won            int    `json:"won"`
	Drawn          int    `json:"drawn"`
	Lost           int    `json:"lost"`
	GoalsFor       int    `json:"goalsFor"`
	GoalsAgainst   int    `json:"goalsAgainst"`
	GoalDiff       int    `json:"goalDiff"`
	Points         int    `json:"points"`
	FairPlayPoints int    `json:"fairPlayPoints"`
}

// StandingsResponse es la tabla de posiciones completa.
type StandingsResponse struct {
	TournamentName string                `json:"tournamentName"`
	Tiebreakers    []string              `json:"tiebreakers"`
	Rows           []StandingRowResponse `json:"rows"`
}

// PlayerStatsResponse son las estadisticas de un jugador en camelCase.
type PlayerStatsResponse struct {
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

// PlayersResponse es el directorio oficial de jugadores.
type PlayersResponse struct {
	Players []PlayerStatsResponse `json:"players"`
}

// AwardResponse es un premio del cuadro de honor.
type AwardResponse struct {
	Rank       int    `json:"rank"`
	PlayerID   string `json:"playerId"`
	PlayerName string `json:"playerName"`
	TeamID     string `json:"teamId"`
	TeamName   string `json:"teamName"`
	Value      int    `json:"value"`
	Detail     string `json:"detail"`
}

// AwardsResponse es el cuadro de honor del torneo.
type AwardsResponse struct {
	Pichichi          []AwardResponse `json:"pichichi"`
	VallaMenosVencida []AwardResponse `json:"vallaMenosVencida"`
	MVPTorneo         []AwardResponse `json:"mvpTorneo"`
}

// newStandingRowResponse mapea una fila de dominio al DTO publico.
func newStandingRowResponse(row domain.StandingRow) StandingRowResponse {
	return StandingRowResponse{
		Position:       row.Position,
		TeamID:         row.TeamID,
		TeamName:       row.TeamName,
		Played:         row.Stats.Played,
		Won:            row.Stats.Won,
		Drawn:          row.Stats.Drawn,
		Lost:           row.Stats.Lost,
		GoalsFor:       row.Stats.GoalsFor,
		GoalsAgainst:   row.Stats.GoalsAgainst,
		GoalDiff:       row.Stats.GoalDiff,
		Points:         row.Stats.Points,
		FairPlayPoints: row.Stats.FairPlayPoints,
	}
}

// newStandingsResponse mapea el resultado del caso de uso al DTO publico.
func newStandingsResponse(res *usecase.StandingsResult) StandingsResponse {
	rows := make([]StandingRowResponse, 0, len(res.Rows))
	for _, row := range res.Rows {
		rows = append(rows, newStandingRowResponse(row))
	}
	tiebreakers := res.Tiebreakers
	if tiebreakers == nil {
		tiebreakers = []string{}
	}
	return StandingsResponse{
		TournamentName: res.TournamentName,
		Tiebreakers:    tiebreakers,
		Rows:           rows,
	}
}

// newPlayerStatsResponse mapea las estadisticas de un jugador al DTO publico.
func newPlayerStatsResponse(p domain.PlayerStats) PlayerStatsResponse {
	return PlayerStatsResponse{
		PlayerID:      p.PlayerID,
		FullName:      p.FullName,
		TeamID:        p.TeamID,
		TeamName:      p.TeamName,
		JerseyNumber:  p.JerseyNumber,
		MatchesPlayed: p.MatchesPlayed,
		Goals:         p.Goals,
		YellowCards:   p.YellowCards,
		RedCards:      p.RedCards,
		MVPs:          p.MVPs,
		GoalsConceded: p.GoalsConceded,
		IsGoalkeeper:  p.IsGoalkeeper,
		IsCaptain:     p.IsCaptain,
		IsSuspended:   p.IsSuspended,
	}
}

// newPlayersResponse mapea el directorio de jugadores al DTO publico.
func newPlayersResponse(res *usecase.PlayersResult) PlayersResponse {
	players := make([]PlayerStatsResponse, 0, len(res.Players))
	for _, p := range res.Players {
		players = append(players, newPlayerStatsResponse(p))
	}
	return PlayersResponse{Players: players}
}

// newAwardsResponse mapea el cuadro de honor al DTO publico.
func newAwardsResponse(res *usecase.AwardsResult) AwardsResponse {
	return AwardsResponse{
		Pichichi:          newAwardsList(res.Pichichi),
		VallaMenosVencida: newAwardsList(res.VallaMenosVencida),
		MVPTorneo:         newAwardsList(res.MVPTorneo),
	}
}

// newAwardsList mapea una categoria de premios.
func newAwardsList(awards []domain.Award) []AwardResponse {
	out := make([]AwardResponse, 0, len(awards))
	for _, a := range awards {
		out = append(out, AwardResponse{
			Rank:       a.Rank,
			PlayerID:   a.PlayerID,
			PlayerName: a.PlayerName,
			TeamID:     a.TeamID,
			TeamName:   a.TeamName,
			Value:      a.Value,
			Detail:     a.Detail,
		})
	}
	return out
}

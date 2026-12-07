package standings

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/standings"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// TeamRefResponse es la referencia minima a un equipo dentro de un partido.
type TeamRefResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PlayerEventResponse es un evento de mesa del reporte de un jugador.
type PlayerEventResponse struct {
	ID                string     `json:"id"`
	EventType         string     `json:"eventType"`
	Period            int        `json:"period"`
	MatchMinute       int        `json:"matchMinute"`
	ElapsedMSInPeriod int64      `json:"elapsedMsInPeriod"`
	VoidedAtUTC       *time.Time `json:"voidedAtUtc,omitempty"`
}

// PlayerMatchReportResponse es un partido del reporte de un jugador.
type PlayerMatchReportResponse struct {
	MatchID        string                `json:"matchId"`
	ScheduledAtUTC time.Time             `json:"scheduledAtUtc"`
	Status         string                `json:"status"`
	HomeTeam       TeamRefResponse       `json:"homeTeam"`
	AwayTeam       TeamRefResponse       `json:"awayTeam"`
	HomeScore      int                   `json:"homeScore"`
	AwayScore      int                   `json:"awayScore"`
	IsMVP          bool                  `json:"isMvp"`
	Events         []PlayerEventResponse `json:"events"`
}

// PlayerEventsResponse es el reporte de un jugador: lo que la mesa tecnica
// registro de el, partido a partido.
type PlayerEventsResponse struct {
	PlayerID string                      `json:"playerId"`
	Matches  []PlayerMatchReportResponse `json:"matches"`
}

// newPlayerEventsResponse mapea el resultado del caso de uso al DTO.
func newPlayerEventsResponse(result *usecase.PlayerEventsResult) PlayerEventsResponse {
	matches := make([]PlayerMatchReportResponse, 0, len(result.Matches))
	for _, m := range result.Matches {
		matches = append(matches, PlayerMatchReportResponse{
			MatchID:        m.MatchID,
			ScheduledAtUTC: m.ScheduledAt.UTC(),
			Status:         m.Status,
			HomeTeam:       TeamRefResponse{ID: m.HomeTeamID, Name: m.HomeTeamName},
			AwayTeam:       TeamRefResponse{ID: m.AwayTeamID, Name: m.AwayTeamName},
			HomeScore:      m.HomeScore,
			AwayScore:      m.AwayScore,
			IsMVP:          m.IsMVP,
			Events:         newPlayerEventResponses(m.Events),
		})
	}
	return PlayerEventsResponse{PlayerID: result.PlayerID, Matches: matches}
}

// newPlayerEventResponses mapea los eventos del reporte.
func newPlayerEventResponses(events []domain.PlayerEvent) []PlayerEventResponse {
	out := make([]PlayerEventResponse, 0, len(events))
	for _, e := range events {
		out = append(out, PlayerEventResponse{
			ID:                e.ID,
			EventType:         e.Type,
			Period:            e.Period,
			MatchMinute:       e.MatchMinute,
			ElapsedMSInPeriod: e.ElapsedMSInPeriod,
			VoidedAtUTC:       e.VoidedAtUTC,
		})
	}
	return out
}

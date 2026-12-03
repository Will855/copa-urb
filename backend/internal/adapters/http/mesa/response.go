package mesa

import (
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
)

// MatchSnapshot es el estado canonico del partido que ve la consola.
type MatchSnapshot struct {
	MatchID      string `json:"matchId"`
	TournamentID string `json:"tournamentId"`
	Status       string `json:"status"`
	StateVersion int64  `json:"stateVersion"`

	HomeTeamID string `json:"homeTeamId"`
	AwayTeamID string `json:"awayTeamId"`
	HomeScore  int    `json:"homeScore"`
	AwayScore  int    `json:"awayScore"`

	HomeFoulsPeriod    int `json:"homeFoulsPeriod"`
	AwayFoulsPeriod    int `json:"awayFoulsPeriod"`
	HomeTimeoutsPeriod int `json:"homeTimeoutsPeriod"`
	AwayTimeoutsPeriod int `json:"awayTimeoutsPeriod"`

	MVPPlayerID string `json:"mvpPlayerId,omitempty"`

	Clock ClockSnapshot `json:"clock"`
}

// ClockSnapshot es el estado del reloj autoritativo.
//
// El cliente calcula el tiempo local restando startedAtUtc de serverNowUtc.
type ClockSnapshot struct {
	Period        int        `json:"period"`
	IsRunning     bool       `json:"isRunning"`
	StartedAtUTC  *time.Time `json:"startedAtUtc,omitempty"`
	AccumulatedMS int64      `json:"accumulatedMs"`
	ElapsedMS     int64      `json:"elapsedMs"`
	ServerNowUTC  time.Time  `json:"serverNowUtc"`
}

// EventSnapshot es un evento del acta.
type EventSnapshot struct {
	EventID         string         `json:"eventId"`
	EventType       string         `json:"eventType"`
	TeamID          string         `json:"teamId,omitempty"`
	PlayerID        string         `json:"playerId,omitempty"`
	Period          int            `json:"period"`
	MatchMinute     int            `json:"matchMinute"`
	ElapsedMSPeriod int64          `json:"elapsedMsInPeriod"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	VoidedAtUTC     *time.Time     `json:"voidedAtUtc,omitempty"`
}

// CommandResponse es la respuesta de un comando de mesa.
type CommandResponse struct {
	Match        MatchSnapshot  `json:"match"`
	Event        *EventSnapshot `json:"event,omitempty"`
	Applied      bool           `json:"applied"`
	Duplicate    bool           `json:"duplicate,omitempty"`
	StateVersion int64          `json:"stateVersion"`
}

// ClaimResponse es la respuesta del reclamo de rol de mesa.
type ClaimResponse struct {
	Match        MatchSnapshot `json:"match"`
	OperatorRole string        `json:"operatorRole"`
	DeviceID     string        `json:"deviceId"`
}

// SyncResponse es la respuesta del lote de sincronizacion offline.
type SyncResponse struct {
	Results []SyncMutationResult `json:"results"`
}

// SyncMutationResult es el resultado de una mutacion del lote.
type SyncMutationResult struct {
	ClientMutationID string `json:"clientMutationId"`
	// Status es APPLIED, REJECTED_CONFLICT o REJECTED_MATCH_FINISHED.
	Status       string `json:"status"`
	StateVersion int64  `json:"stateVersion"`
	Duplicate    bool   `json:"duplicate,omitempty"`
	Message      string `json:"message,omitempty"`
}

// matchSnapshot mapea la entidad de dominio al DTO de salida.
func matchSnapshot(m *match.Match, now time.Time) MatchSnapshot {
	return MatchSnapshot{
		MatchID:      m.ID,
		TournamentID: m.TournamentID,
		Status:       string(m.Status),
		StateVersion: m.StateVersion,
		HomeTeamID:   m.HomeTeamID,
		AwayTeamID:   m.AwayTeamID,
		HomeScore:    m.HomeScore,
		AwayScore:    m.AwayScore,

		HomeFoulsPeriod:    m.HomeFoulsPeriod,
		AwayFoulsPeriod:    m.AwayFoulsPeriod,
		HomeTimeoutsPeriod: m.HomeTimeoutsPeriod,
		AwayTimeoutsPeriod: m.AwayTimeoutsPeriod,

		MVPPlayerID: m.MVPPlayerID,
		Clock: ClockSnapshot{
			Period:        m.Clock.Period,
			IsRunning:     m.Clock.IsRunning,
			StartedAtUTC:  m.Clock.StartedAtUTC,
			AccumulatedMS: m.Clock.AccumulatedMS,
			ElapsedMS:     m.Clock.ElapsedMS(now),
			ServerNowUTC:  now.UTC(),
		},
	}
}

// eventSnapshot mapea un evento de acta al DTO de salida.
func eventSnapshot(ev *match.MatchEvent) *EventSnapshot {
	if ev == nil {
		return nil
	}
	return &EventSnapshot{
		EventID:         ev.ID,
		EventType:       string(ev.Type),
		TeamID:          ev.TeamID,
		PlayerID:        ev.PlayerID,
		Period:          ev.Period,
		MatchMinute:     ev.MatchMinute,
		ElapsedMSPeriod: ev.ElapsedMSInPeriod,
		Metadata:        ev.Metadata,
		VoidedAtUTC:     ev.VoidedAtUTC,
	}
}

// commandResponse mapea el resultado del caso de uso al DTO de salida.
func commandResponse(res *mesa.CommandResult, now time.Time) CommandResponse {
	return CommandResponse{
		Match:        matchSnapshot(res.Match, now),
		Event:        eventSnapshot(res.Event),
		Applied:      res.MutationStatus == mesa.MutationApplied,
		Duplicate:    res.Duplicate,
		StateVersion: res.StateVersion,
	}
}

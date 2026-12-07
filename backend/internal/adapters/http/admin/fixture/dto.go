package fixture

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
)

// CreateMatchRequest es el cuerpo de POST /admin/tournaments/:id/matches.
type CreateMatchRequest struct {
	// Phase es la fase del torneo (vacia = REGULAR).
	Phase string `json:"phase"`
	// ScheduledAtUtc es la fecha y hora UTC de la cita (RFC 3339).
	ScheduledAtUtc string `json:"scheduledAtUtc"`
	// HomeTeamId y AwayTeamId son los equipos local y visitante.
	HomeTeamId string `json:"homeTeamId"`
	AwayTeamId string `json:"awayTeamId"`
}

// RoundRobinRequest es el cuerpo de
// POST /admin/tournaments/:id/matches/round-robin.
type RoundRobinRequest struct {
	// Phase es la fase a generar (vacia = REGULAR).
	Phase string `json:"phase"`
	// StartsAtUtc es la fecha base del primer partido (RFC 3339).
	StartsAtUtc string `json:"startsAtUtc"`
	// RoundIntervalMinutes separa dos rondas consecutivas.
	RoundIntervalMinutes int `json:"roundIntervalMinutes"`
	// TeamIds acota la generacion a un subconjunto de equipos (opcional).
	TeamIds []string `json:"teamIds"`
}

// OverrideMatchRequest es el cuerpo de
// PATCH /admin/matches/:matchId/override.
//
// Los punteros distinguen "no tocar" de "poner a cero".
type OverrideMatchRequest struct {
	HomeScore *int    `json:"homeScore"`
	AwayScore *int    `json:"awayScore"`
	Status    *string `json:"status"`
	Reason    string  `json:"reason"`
}

// MatchResponse es la representacion JSON de un partido.
type MatchResponse struct {
	Id                     string  `json:"id"`
	TournamentId           string  `json:"tournamentId"`
	Phase                  string  `json:"phase"`
	ScheduledAtUtc         string  `json:"scheduledAtUtc"`
	Status                 string  `json:"status"`
	HomeTeamId             string  `json:"homeTeamId"`
	AwayTeamId             string  `json:"awayTeamId"`
	HomeScore              int     `json:"homeScore"`
	AwayScore              int     `json:"awayScore"`
	HomeFoulsPeriod        int     `json:"homeFoulsPeriod"`
	AwayFoulsPeriod        int     `json:"awayFoulsPeriod"`
	HomeTimeoutsPeriod     int     `json:"homeTimeoutsPeriod"`
	AwayTimeoutsPeriod     int     `json:"awayTimeoutsPeriod"`
	MvpPlayerId            *string `json:"mvpPlayerId,omitempty"`
	ClockPeriod            int     `json:"clockPeriod"`
	ClockIsRunning         bool    `json:"clockIsRunning"`
	ClockStartedAtUtc      *string `json:"clockStartedAtUtc,omitempty"`
	ClockAccumulatedMs     int64   `json:"clockAccumulatedMs"`
	StateVersion           int64   `json:"stateVersion"`
	ClockOperatorDeviceId  *string `json:"clockOperatorDeviceId,omitempty"`
	EventsOperatorDeviceId *string `json:"eventsOperatorDeviceId,omitempty"`
	CreatedAtUtc           string  `json:"createdAtUtc"`
	UpdatedAtUtc           string  `json:"updatedAtUtc"`
}

// MatchEventResponse es la representacion JSON de un evento del partido.
type MatchEventResponse struct {
	Id                string         `json:"id"`
	TournamentId      string         `json:"tournamentId"`
	MatchId           string         `json:"matchId"`
	EventType         string         `json:"eventType"`
	TeamId            *string        `json:"teamId,omitempty"`
	PlayerId          *string        `json:"playerId,omitempty"`
	Period            int            `json:"period"`
	MatchMinute       int            `json:"matchMinute"`
	ElapsedMsInPeriod int64          `json:"elapsedMsInPeriod"`
	Metadata          map[string]any `json:"metadata,omitempty"`
	RecordedByUserId  *string        `json:"recordedByUserId,omitempty"`
	DeviceId          *string        `json:"deviceId,omitempty"`
	OccurredAtUtc     string         `json:"occurredAtUtc"`
	VoidedAtUtc       *string        `json:"voidedAtUtc,omitempty"`
}

// MatchDetailResponse es el partido con su linea de tiempo de eventos.
type MatchDetailResponse struct {
	Match  MatchResponse        `json:"match"`
	Events []MatchEventResponse `json:"events"`
}

// RoundRobinResponse informa de los partidos generados.
type RoundRobinResponse struct {
	Phase    string   `json:"phase"`
	Created  int      `json:"created"`
	MatchIds []string `json:"matchIds"`
}

// toMatchResponse mapea la entidad de dominio a la respuesta JSON.
func toMatchResponse(m domain.Match) MatchResponse {
	return MatchResponse{
		Id:                     m.ID,
		TournamentId:           m.TournamentID,
		Phase:                  m.Phase,
		ScheduledAtUtc:         formatTime(m.ScheduledAtUTC),
		Status:                 string(m.Status),
		HomeTeamId:             m.HomeTeamID,
		AwayTeamId:             m.AwayTeamID,
		HomeScore:              m.HomeScore,
		AwayScore:              m.AwayScore,
		HomeFoulsPeriod:        m.HomeFoulsPeriod,
		AwayFoulsPeriod:        m.AwayFoulsPeriod,
		HomeTimeoutsPeriod:     m.HomeTimeoutsPeriod,
		AwayTimeoutsPeriod:     m.AwayTimeoutsPeriod,
		MvpPlayerId:            m.MVPPlayerID,
		ClockPeriod:            m.ClockPeriod,
		ClockIsRunning:         m.ClockIsRunning,
		ClockStartedAtUtc:      formatOptionalTime(m.ClockStartedAtUTC),
		ClockAccumulatedMs:     m.ClockAccumulatedMS,
		StateVersion:           m.StateVersion,
		ClockOperatorDeviceId:  m.ClockOperatorDeviceID,
		EventsOperatorDeviceId: m.EventsOperatorDeviceID,
		CreatedAtUtc:           formatTime(m.CreatedAtUTC),
		UpdatedAtUtc:           formatTime(m.UpdatedAtUTC),
	}
}

// toMatchEventResponse mapea un evento de dominio a la respuesta JSON.
func toMatchEventResponse(ev domain.MatchEvent) MatchEventResponse {
	return MatchEventResponse{
		Id:                ev.ID,
		TournamentId:      ev.TournamentID,
		MatchId:           ev.MatchID,
		EventType:         ev.EventType,
		TeamId:            ev.TeamID,
		PlayerId:          ev.PlayerID,
		Period:            ev.Period,
		MatchMinute:       ev.MatchMinute,
		ElapsedMsInPeriod: ev.ElapsedMSInPeriod,
		Metadata:          ev.Metadata,
		RecordedByUserId:  ev.RecordedByUserID,
		DeviceId:          ev.DeviceID,
		OccurredAtUtc:     formatTime(ev.OccurredAtUTC),
		VoidedAtUtc:       formatOptionalTime(ev.VoidedAtUTC),
	}
}

// formatTime serializa un instante en RFC 3339 UTC.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// formatOptionalTime serializa un instante opcional en RFC 3339 UTC.
func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)
	return &s
}

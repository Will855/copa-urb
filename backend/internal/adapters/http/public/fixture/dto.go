// Package fixture expone el calendario publico de partidos de un torneo:
// el calendario completo con el partido en vivo destacado y el detalle del
// acta con su linea de tiempo de eventos.
//
// Es un adaptador delgado: traduce HTTP <-> casos de uso, sin reglas de
// negocio. No exige autenticacion.
package fixture

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
)

// TeamResponse es la referencia minima a un equipo dentro de un partido.
//
// El nombre se resuelve desde el directorio de equipos del torneo: la entidad
// de partido solo guarda identificadores.
type TeamResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MatchResponse es la representacion JSON publica de un partido.
type MatchResponse struct {
	ID                 string       `json:"id"`
	TournamentID       string       `json:"tournamentId"`
	Phase              string       `json:"phase"`
	ScheduledAtUtc     string       `json:"scheduledAtUtc"`
	Status             string       `json:"status"`
	HomeTeam           TeamResponse `json:"homeTeam"`
	AwayTeam           TeamResponse `json:"awayTeam"`
	HomeScore          int          `json:"homeScore"`
	AwayScore          int          `json:"awayScore"`
	ClockPeriod        int          `json:"clockPeriod"`
	ClockIsRunning     bool         `json:"clockIsRunning"`
	ClockStartedAtUtc  *string      `json:"clockStartedAtUtc,omitempty"`
	ClockAccumulatedMs int64        `json:"clockAccumulatedMs"`
	MvpPlayerID        *string      `json:"mvpPlayerId,omitempty"`
	StateVersion       int64        `json:"stateVersion"`
}

// MatchEventResponse es una entrada de la linea de tiempo del partido.
//
// Se omiten los identificadores del operador de mesa (usuario y dispositivo):
// son datos de auditoria interna, no del acta publica.
type MatchEventResponse struct {
	ID                string         `json:"id"`
	EventType         string         `json:"eventType"`
	TeamID            *string        `json:"teamId,omitempty"`
	TeamName          string         `json:"teamName,omitempty"`
	PlayerID          *string        `json:"playerId,omitempty"`
	Period            int            `json:"period"`
	MatchMinute       int            `json:"matchMinute"`
	ElapsedMsInPeriod int64          `json:"elapsedMsInPeriod"`
	Metadata          map[string]any `json:"metadata,omitempty"`
	OccurredAtUtc     string         `json:"occurredAtUtc"`
	VoidedAtUtc       *string        `json:"voidedAtUtc,omitempty"`
}

// MatchDetailResponse es el acta del partido con su linea de tiempo.
type MatchDetailResponse struct {
	Match  MatchResponse        `json:"match"`
	Events []MatchEventResponse `json:"events"`
}

// ScheduleResponse es el calendario del torneo con el partido en vivo
// destacado.
//
// Matches incluye todos los partidos (SCHEDULED, LIVE y FINISHED) ordenados
// por fecha: el cliente filtra los resultados por estado.
type ScheduleResponse struct {
	TournamentID   string          `json:"tournamentId"`
	TournamentName string          `json:"tournamentName"`
	Slug           string          `json:"slug"`
	LiveMatch      *MatchResponse  `json:"liveMatch"`
	Matches        []MatchResponse `json:"matches"`
}

// toMatchResponse mapea la entidad de dominio a su DTO publico.
func toMatchResponse(m domain.Match, teamNames map[string]string) MatchResponse {
	return MatchResponse{
		ID:                 m.ID,
		TournamentID:       m.TournamentID,
		Phase:              m.Phase,
		ScheduledAtUtc:     formatTime(m.ScheduledAtUTC),
		Status:             string(m.Status),
		HomeTeam:           toTeamResponse(m.HomeTeamID, teamNames),
		AwayTeam:           toTeamResponse(m.AwayTeamID, teamNames),
		HomeScore:          m.HomeScore,
		AwayScore:          m.AwayScore,
		ClockPeriod:        m.ClockPeriod,
		ClockIsRunning:     m.ClockIsRunning,
		ClockStartedAtUtc:  formatOptionalTime(m.ClockStartedAtUTC),
		ClockAccumulatedMs: m.ClockAccumulatedMS,
		MvpPlayerID:        m.MVPPlayerID,
		StateVersion:       m.StateVersion,
	}
}

// toMatchResponseList mapea una lista de partidos a su DTO publico.
func toMatchResponseList(items []domain.Match, teamNames map[string]string) []MatchResponse {
	out := make([]MatchResponse, 0, len(items))
	for _, m := range items {
		out = append(out, toMatchResponse(m, teamNames))
	}
	return out
}

// toTeamResponse resuelve el nombre de un equipo por su identificador.
//
// Un equipo que no aparece en el directorio se devuelve con nombre vacio en
// vez de omitir el partido: el calendario nunca pierde una fila.
func toTeamResponse(teamID string, teamNames map[string]string) TeamResponse {
	return TeamResponse{ID: teamID, Name: teamNames[teamID]}
}

// toEventResponse mapea un evento de dominio a su DTO publico.
func toEventResponse(ev domain.MatchEvent, teamNames map[string]string) MatchEventResponse {
	out := MatchEventResponse{
		ID:                ev.ID,
		EventType:         ev.EventType,
		TeamID:            ev.TeamID,
		PlayerID:          ev.PlayerID,
		Period:            ev.Period,
		MatchMinute:       ev.MatchMinute,
		ElapsedMsInPeriod: ev.ElapsedMSInPeriod,
		Metadata:          ev.Metadata,
		OccurredAtUtc:     formatTime(ev.OccurredAtUTC),
		VoidedAtUtc:       formatOptionalTime(ev.VoidedAtUTC),
	}
	if ev.TeamID != nil {
		out.TeamName = teamNames[*ev.TeamID]
	}
	return out
}

// toEventResponseList mapea la linea de tiempo completa.
func toEventResponseList(events []domain.MatchEvent, teamNames map[string]string) []MatchEventResponse {
	out := make([]MatchEventResponse, 0, len(events))
	for _, ev := range events {
		out = append(out, toEventResponse(ev, teamNames))
	}
	return out
}

// toDetailResponse mapea el acta completa del partido.
func toDetailResponse(detail domain.MatchDetail, teamNames map[string]string) MatchDetailResponse {
	return MatchDetailResponse{
		Match:  toMatchResponse(detail.Match, teamNames),
		Events: toEventResponseList(detail.Events, teamNames),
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

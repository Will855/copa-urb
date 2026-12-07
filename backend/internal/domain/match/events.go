package match

import (
	"time"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// ApplyEvent aplica un evento de acta sobre el partido y devuelve el evento
// creado (sin persistir: la persistencia la hace el caso de uso dentro de la
// misma transaccion que actualiza el marcador).
//
// elapsedMS es el tiempo transcurrido del periodo en el momento del evento:
// normalmente lo aporta el reloj autoritativo, y en modo offline el valor
// local capturado por el dispositivo.
func (m *Match) ApplyEvent(kind EventType, teamID, playerID string, rules Rules, elapsedMS int64, now time.Time) (MatchEvent, error) {
	if m.Status == StatusFinished {
		return MatchEvent{}, ErrMatchFinished
	}
	if m.Status != StatusLive {
		return MatchEvent{}, ErrInvalidTransition("el partido no esta en vivo")
	}
	if teamID != "" && !m.Participa(teamID) {
		return MatchEvent{}, ErrTeamNotInMatch(teamID)
	}

	period := m.Clock.Period
	ev := MatchEvent{
		TournamentID:      m.TournamentID,
		MatchID:           m.ID,
		Type:              kind,
		TeamID:            teamID,
		PlayerID:          playerID,
		Period:            period,
		MatchMinute:       rules.OfficialMinute(period, elapsedMS),
		ElapsedMSInPeriod: elapsedMS,
		Metadata:          map[string]any{},
		OccurredAtUTC:     now.UTC(),
	}

	switch kind {
	case EventGoal:
		if teamID == "" {
			return MatchEvent{}, ErrMissingTeam(string(kind))
		}
		m.incrementScore(teamID)
		ev.Metadata["scoreAfter"] = m.ScoreOf(teamID)

	case EventFoul:
		if teamID == "" {
			return MatchEvent{}, ErrMissingTeam(string(kind))
		}
		m.incrementFouls(teamID)
		ev.Metadata["foulsInPeriod"] = m.FoulsOf(teamID)
		ev.Metadata["foulLimitReached"] = rules.FoulLimitReached(m.FoulsOf(teamID))

	case EventTimeout:
		if teamID == "" {
			return MatchEvent{}, ErrMissingTeam(string(kind))
		}
		if err := rules.CheckTimeout(m.TimeoutsOf(teamID)); err != nil {
			return MatchEvent{}, err
		}
		m.incrementTimeouts(teamID)
		ev.Metadata["timeoutsInPeriod"] = m.TimeoutsOf(teamID)

	case EventYellow, EventRed:
		if teamID == "" {
			return MatchEvent{}, ErrMissingTeam(string(kind))
		}

	default:
		return MatchEvent{}, contract.Validation("tipo de evento no soportado", map[string]any{
			"eventType": string(kind),
		})
	}

	return ev, nil
}

// VoidEvent anula logicamente un evento y revierte su efecto sobre el
// marcador y los contadores del periodo.
//
// El rastro historico se conserva: el evento queda marcado con voided_at.
func (m *Match) VoidEvent(ev MatchEvent) error {
	if ev.IsVoided() {
		return ErrInvalidTransition("el evento ya esta anulado")
	}
	switch ev.Type {
	case EventGoal:
		m.decrementScore(ev.TeamID)
	case EventFoul:
		m.decrementFouls(ev.TeamID)
	case EventTimeout:
		m.decrementTimeouts(ev.TeamID)
	}
	return nil
}

// ShouldStopClock indica si el evento debe detener el reloj.
//
// Regla del reloj cronometrado (STOPPAGE): una falta o un timeout detienen
// el reloj de forma atomica. Con reloj continuo (RUNNING) el tiempo sigue
// corriendo aunque haya paradas.
func (r Rules) ShouldStopClock(kind EventType) bool {
	if !r.IsStoppage() {
		return false
	}
	return kind == EventFoul || kind == EventTimeout
}

package mesa

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// applyDomain aplica la transicion de dominio del comando sobre el partido.
//
// Devuelve el evento del acta implicado (si lo hay) y las publicaciones de
// eventos de dominio. No persiste: lo hace applyInTx, en la misma transaccion.
func (s *Service) applyDomain(ctx context.Context, m *match.Match, cmd Command, role contract.OperatorRole, rules match.Rules, now time.Time) (*CommandResult, error) {
	res := &CommandResult{Match: m}
	elapsed := s.elapsedFor(m, cmd, now)

	switch cmd.Kind {
	case match.CommandStart:
		if err := m.Start(now); err != nil {
			return nil, err
		}
		res.Publications = append(res.Publications, s.clockPublication(m, now))
		res.Publications = append(res.Publications, publication{
			Type: events.TypeMatchStarted,
			Payload: map[string]any{
				"status": string(m.Status),
				"clock":  clockPayload(m, now),
			},
		})

	case match.CommandPause:
		if err := m.Clock.Pause(now); err != nil {
			return nil, err
		}
		res.Publications = append(res.Publications, s.clockPublication(m, now))

	case match.CommandSwitchPeriod:
		// Cambiar de periodo reinicia el reloj y las faltas y timeouts del
		// periodo (regla oficial de futsal, implementada en el dominio).
		m.Clock.SwitchPeriod(now)
		m.HomeFoulsPeriod = 0
		m.AwayFoulsPeriod = 0
		m.HomeTimeoutsPeriod = 0
		m.AwayTimeoutsPeriod = 0
		ev := match.MatchEvent{
			Type:              match.EventPeriodSwitch,
			Period:            m.Clock.Period,
			MatchMinute:       rules.OfficialMinute(m.Clock.Period, 0),
			ElapsedMSInPeriod: 0,
			Metadata:          map[string]any{"period": m.Clock.Period},
			OccurredAtUTC:     now,
		}
		res.Event = &ev
		res.PersistEvent = true
		res.Publications = append(res.Publications, s.clockPublication(m, now))
		res.Publications = append(res.Publications, s.eventPublication(m, &ev))

	case match.CommandTimeout:
		ev, err := m.ApplyEvent(match.EventTimeout, cmd.TeamID, cmd.PlayerID, rules, elapsed, now)
		if err != nil {
			return nil, err
		}
		res.Event = &ev
		res.PersistEvent = true
		// Con reloj cronometrado el timeout detiene el reloj de forma atomica.
		if rules.ShouldStopClock(match.EventTimeout) {
			m.Clock.Stop(now)
		}
		res.Publications = append(res.Publications, s.clockPublication(m, now))
		res.Publications = append(res.Publications, s.eventPublication(m, &ev))

	case match.CommandFinish:
		if err := s.validateMVP(ctx, m, cmd.MVPPlayerID); err != nil {
			return nil, err
		}
		if err := m.Finish(cmd.MVPPlayerID, now); err != nil {
			return nil, err
		}
		res.Publications = append(res.Publications, s.clockPublication(m, now))
		res.Publications = append(res.Publications, publication{
			Type: events.TypeMatchFinished,
			Payload: map[string]any{
				"homeScore":   m.HomeScore,
				"awayScore":   m.AwayScore,
				"mvpPlayerId": m.MVPPlayerID,
				"status":      string(m.Status),
			},
		})

	case match.CommandGoal, match.CommandFoul, match.CommandYellow, match.CommandRed:
		kind := eventTypeOf(cmd.Kind)
		if err := s.validatePlayer(ctx, m, cmd); err != nil {
			return nil, err
		}
		ev, err := m.ApplyEvent(kind, cmd.TeamID, cmd.PlayerID, rules, elapsed, now)
		if err != nil {
			return nil, err
		}
		if kind == match.EventYellow || kind == match.EventRed {
			s.attachDiscipline(ctx, m, &ev, rules)
		}
		res.Event = &ev
		res.PersistEvent = true
		// Excepcion controlada: con reloj cronometrado, la falta (Operador 2)
		// detiene el reloj en la misma transaccion.
		if rules.ShouldStopClock(kind) {
			m.Clock.Stop(now)
			res.Publications = append(res.Publications, s.clockPublication(m, now))
		}
		res.Publications = append(res.Publications, s.eventPublication(m, &ev))
		if kind == match.EventGoal {
			res.Publications = append(res.Publications, publication{
				Type: events.TypeMatchScoreUpdated,
				Payload: map[string]any{
					"homeScore": m.HomeScore,
					"awayScore": m.AwayScore,
					"teamId":    cmd.TeamID,
				},
			})
		}

	case match.CommandUndo:
		return s.applyUndo(ctx, m, cmd, now)

	default:
		return nil, contract.Validation("comando de mesa desconocido", map[string]any{
			"command": string(cmd.Kind),
		})
	}

	return res, nil
}

// applyUndo anula logicamente un evento y revierte el marcador.
func (s *Service) applyUndo(ctx context.Context, m *match.Match, cmd Command, now time.Time) (*CommandResult, error) {
	if cmd.EventID == "" {
		return nil, contract.Validation("el undo exige el evento a anular", map[string]any{
			"command": string(cmd.Kind),
		})
	}
	ev, err := s.repo.EventByID(ctx, cmd.EventID)
	if err != nil {
		return nil, err
	}
	if ev.MatchID != m.ID {
		return nil, contract.NotFound("el evento no pertenece al partido")
	}
	if ev.IsVoided() {
		return nil, match.ErrInvalidTransition("el evento ya esta anulado")
	}
	if err := m.VoidEvent(*ev); err != nil {
		return nil, err
	}
	if err := s.repo.VoidEvent(ctx, ev.ID, s.userID(ctx), now); err != nil {
		return nil, err
	}
	voidedAt := now.UTC()
	ev.VoidedAtUTC = &voidedAt
	res := &CommandResult{Match: m, Event: ev}
	res.Publications = append(res.Publications, publication{
		Type: events.TypeMatchEventVoided,
		Payload: map[string]any{
			"eventId":   ev.ID,
			"eventType": string(ev.Type),
			"teamId":    ev.TeamID,
			"playerId":  ev.PlayerID,
			"minute":    ev.MatchMinute,
		},
	})
	if ev.Type == match.EventGoal {
		res.Publications = append(res.Publications, publication{
			Type: events.TypeMatchScoreUpdated,
			Payload: map[string]any{
				"homeScore": m.HomeScore,
				"awayScore": m.AwayScore,
				"teamId":    ev.TeamID,
			},
		})
	}
	return res, nil
}

// validatePlayer comprueba que el jugador pertenezca al equipo del evento.
func (s *Service) validatePlayer(ctx context.Context, m *match.Match, cmd Command) error {
	if cmd.PlayerID == "" {
		if cmd.Kind == match.CommandYellow || cmd.Kind == match.CommandRed {
			return contract.Validation("la tarjeta exige un jugador", map[string]any{
				"command": string(cmd.Kind),
			})
		}
		return nil
	}
	if s.players == nil {
		return nil
	}
	playerTeam, err := s.players.TeamOfPlayer(ctx, m.TournamentID, cmd.PlayerID)
	if err != nil {
		return err
	}
	return match.ValidatePlayerTeam(playerTeam, cmd.TeamID)
}

// validateMVP comprueba que el MVP exista y pertenezca a un equipo del partido.
func (s *Service) validateMVP(ctx context.Context, m *match.Match, mvpPlayerID string) error {
	if mvpPlayerID == "" {
		return match.ErrMVPMissing
	}
	if s.players == nil {
		return contract.Internal(nil).WithDetails(map[string]any{
			"reason": "no hay proveedor de jugadores configurado",
		})
	}
	playerTeam, err := s.players.TeamOfPlayer(ctx, m.TournamentID, mvpPlayerID)
	if err != nil {
		return err
	}
	return match.ValidateMVP(playerTeam, m.HomeTeamID, m.AwayTeamID)
}

// attachDiscipline anade el estado disciplinario del jugador al evento.
func (s *Service) attachDiscipline(ctx context.Context, m *match.Match, ev *match.MatchEvent, rules match.Rules) {
	if ev.PlayerID == "" {
		return
	}
	yellows, reds, err := s.repo.PlayerCards(ctx, m.ID, ev.PlayerID)
	if err != nil {
		return
	}
	// La tarjeta que se esta registrando todavia no esta en el acta.
	switch ev.Type {
	case match.EventYellow:
		yellows++
	case match.EventRed:
		reds++
	}
	ev.Metadata["yellowCards"] = yellows
	ev.Metadata["redCards"] = reds
	ev.Metadata["suspended"] = reds > 0 || (rules.YellowCardsSuspension > 0 && yellows > 0 && yellows%rules.YellowCardsSuspension == 0)
	if reds > 0 {
		ev.Metadata["penaltyMinutes"] = rules.RedCardPenaltyMinutes
	}
}

// elapsedFor decide el tiempo transcurrido del periodo del evento.
//
// En modo offline manda el valor local capturado por el dispositivo (para
// reconstruir el minuto exacto); si no hay, se usa el reloj autoritativo.
func (s *Service) elapsedFor(m *match.Match, cmd Command, now time.Time) int64 {
	if cmd.LocalMatchElapsedMS > 0 {
		return cmd.LocalMatchElapsedMS
	}
	if elapsed := m.Clock.ElapsedMS(now); elapsed > 0 {
		return elapsed
	}
	return 0
}

// eventTypeOf traduce el comando a tipo de evento de acta.
func eventTypeOf(kind match.CommandKind) match.EventType {
	switch kind {
	case match.CommandGoal:
		return match.EventGoal
	case match.CommandFoul:
		return match.EventFoul
	case match.CommandYellow:
		return match.EventYellow
	case match.CommandRed:
		return match.EventRed
	}
	return match.EventType(kind)
}

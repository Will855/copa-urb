package fixture

import (
	"context"
	"fmt"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// OverrideMatch aplica una correccion administrativa del acta.
//
// El Admin puede corregir el marcador y/o forzar el estado del partido.
// Reglas:
//
//   - el estado destino debe ser valido (SCHEDULED, LIVE, FINISHED);
//   - si el partido deja de estar LIVE, el reloj se detiene de forma
//     coherente con el CHECK chk_clock_consistency (clock_is_running=false
//     implica clock_started_at_utc=NULL);
//   - el estado_version se incrementa para invalidar caches y WS;
//   - se registra un evento ADMIN_OVERRIDE como auditoria.
func (s *Service) OverrideMatch(ctx context.Context, matchID string, cmd OverrideCommand, actorID string) (domain.Match, error) {
	if matchID == "" {
		return domain.Match{}, contractValidation("matchId es obligatorio", "matchId")
	}

	var updated domain.Match
	err := s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.repo.GetMatchForUpdate(ctx, matchID)
		if err != nil {
			return err
		}

		before := m
		if err := applyOverride(&m, cmd, s.now()); err != nil {
			return err
		}
		m.StateVersion = before.StateVersion + 1
		m.UpdatedAtUTC = s.now()

		if err := s.repo.UpdateMatch(ctx, m); err != nil {
			return fmt.Errorf("fixture: no se pudo actualizar el partido: %w", err)
		}

		ev := adminOverrideEvent(m, before, cmd, actorID, s.now())
		if _, err := s.repo.AppendEvent(ctx, ev); err != nil {
			return fmt.Errorf("fixture: no se pudo registrar el evento ADMIN_OVERRIDE: %w", err)
		}
		updated = m
		return nil
	})
	if err != nil {
		return domain.Match{}, translateError(err)
	}

	s.publish(s.matchEvent(events.TypeMatchScoreUpdated, updated, map[string]any{
		"status":         string(updated.Status),
		"homeScore":      updated.HomeScore,
		"awayScore":      updated.AwayScore,
		"adminOverride":  true,
	}))
	return updated, nil
}

// applyOverride aplica los cambios de acta a un partido.
//
// Si el destino no es LIVE, el reloj se detiene (consolidando el tiempo ya
// consumido en clock_accumulated_ms). Si el destino es LIVE y el reloj no
// estaba en marcha, se arranca con la hora actual.
func applyOverride(m *domain.Match, cmd OverrideCommand, now time.Time) error {
	if cmd.HomeScore != nil || cmd.AwayScore != nil {
		home := m.HomeScore
		away := m.AwayScore
		if cmd.HomeScore != nil {
			home = *cmd.HomeScore
		}
		if cmd.AwayScore != nil {
			away = *cmd.AwayScore
		}
		if err := domain.ValidateScores(home, away); err != nil {
			return translateError(err)
		}
		m.HomeScore = home
		m.AwayScore = away
	}

	if cmd.Status != nil {
		if !domain.CanAdminTransition(m.Status, *cmd.Status) {
			return translateError(domain.ErrInvalidTransition)
		}
		m.Status = *cmd.Status
	}

	switch m.Status {
	case domain.StatusLive:
		// Un partido LIVE puede seguir con el reloj parado: el CHECK solo
		// obliga a que un reloj en marcha tenga clock_started_at_utc y que
		// el reloj parado tenga clock_started_at_utc NULL. El Admin no
		// arranca el reloj: eso es competencia de la mesa tecnica.
		if !m.ClockIsRunning {
			m.ClockStartedAtUTC = nil
		}
	default:
		// Fuera de LIVE el reloj debe quedar parado (chk_clock_consistency).
		domain.StopClock(m, now)
	}
	return nil
}

// adminOverrideEvent construye el evento de auditoria del override.
func adminOverrideEvent(m domain.Match, before domain.Match, cmd OverrideCommand, actorID string, now time.Time) domain.MatchEvent {
	metadata := map[string]any{
		"reason": cmd.Reason,
		"before": map[string]any{
			"status":    string(before.Status),
			"homeScore": before.HomeScore,
			"awayScore": before.AwayScore,
		},
		"after": map[string]any{
			"status":    string(m.Status),
			"homeScore": m.HomeScore,
			"awayScore": m.AwayScore,
		},
	}

	ev := domain.MatchEvent{
		TournamentID:      m.TournamentID,
		MatchID:           m.ID,
		EventType:         domain.EventTypeAdminOverride,
		Period:            m.ClockPeriod,
		MatchMinute:       1,
		ElapsedMSInPeriod: m.ClockAccumulatedMS,
		Metadata:          metadata,
		OccurredAtUTC:     now.UTC(),
	}
	if actorID != "" {
		ev.RecordedByUserID = &actorID
	}
	return ev
}

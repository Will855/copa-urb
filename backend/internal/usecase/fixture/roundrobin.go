package fixture

import (
	"context"
	"fmt"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
)

// DefaultRoundIntervalMinutes es el intervalo por defecto entre rondas.
const DefaultRoundIntervalMinutes = 60

// GenerateRoundRobin crea los partidos que faltan de la ronda regular.
//
// Algoritmo: metodo del circulo (Berger) sobre los equipos del torneo; se
// descartan los pares que ya tienen partido en la fase. La generacion es
// atomica: o se crean todos los partidos o ninguno (transaccion).
//
// La fecha de cada partido se escalona por ronda a partir de StartsAtUTC,
// usando RoundIntervalMinutes como separacion entre rondas consecutivas.
func (s *Service) GenerateRoundRobin(ctx context.Context, cmd RoundRobinCommand) (RoundRobinResult, error) {
	if cmd.TournamentID == "" {
		return RoundRobinResult{}, contractValidation("tournamentId es obligatorio", "tournamentId")
	}
	if err := domain.ValidatePhase(cmd.Phase); err != nil {
		return RoundRobinResult{}, translateError(err)
	}
	phase := cmd.Phase
	if phase == "" {
		phase = domain.PhaseRegular
	}

	participants, err := s.participants(ctx, cmd)
	if err != nil {
		return RoundRobinResult{}, err
	}

	existing, err := s.repo.ListExistingPairs(ctx, cmd.TournamentID, phase)
	if err != nil {
		return RoundRobinResult{}, fmt.Errorf("fixture: no se pudieron listar los pares existentes: %w", err)
	}

	rounds, err := domain.MissingPairs(participants, existing)
	if err != nil {
		return RoundRobinResult{}, translateError(err)
	}

	interval := cmd.RoundIntervalMinutes
	if interval <= 0 {
		interval = DefaultRoundIntervalMinutes
	}
	base := cmd.StartsAtUTC.UTC()
	if base.IsZero() {
		base = s.now()
	}

	now := s.now()
	matches := make([]domain.Match, 0)
	for i, round := range rounds {
		roundStart := base.Add(time.Duration(i*interval) * time.Minute)
		for _, p := range round {
			matches = append(matches, domain.Match{
				TournamentID:       cmd.TournamentID,
				Phase:              phase,
				ScheduledAtUTC:     roundStart,
				Status:             domain.StatusScheduled,
				HomeTeamID:         p.HomeTeamID,
				AwayTeamID:         p.AwayTeamID,
				ClockPeriod:        1,
				ClockIsRunning:     false,
				ClockAccumulatedMS: 0,
				StateVersion:       1,
				CreatedAtUTC:       now,
				UpdatedAtUTC:       now,
			})
		}
	}

	result := RoundRobinResult{Phase: phase}
	if len(matches) == 0 {
		return result, nil
	}

	ids := make([]string, 0, len(matches))
	err = s.txManager.WithinTx(ctx, func(ctx context.Context) error {
		inserted, err := s.repo.InsertMatches(ctx, matches)
		if err != nil {
			return fmt.Errorf("fixture: no se pudieron insertar los partidos: %w", err)
		}
		ids = inserted
		return nil
	})
	if err != nil {
		return RoundRobinResult{}, err
	}

	result.Created = len(ids)
	result.MatchIDs = ids
	return result, nil
}

// participants resuelve el conjunto de equipos a los que aplicar el
// round-robin: los indicados en el comando o, si no hay, todos los del
// torneo. Los equipos indicados se validan contra el torneo.
func (s *Service) participants(ctx context.Context, cmd RoundRobinCommand) ([]string, error) {
	if len(cmd.TeamIDs) == 0 {
		ids, err := s.repo.ListTournamentTeamIDs(ctx, cmd.TournamentID)
		if err != nil {
			return nil, fmt.Errorf("fixture: no se pudieron listar los equipos del torneo: %w", err)
		}
		return ids, nil
	}

	for _, id := range cmd.TeamIDs {
		tournamentID, err := s.repo.TeamTournamentID(ctx, id)
		if err != nil {
			return nil, translateError(err)
		}
		if tournamentID != cmd.TournamentID {
			return nil, translateError(domain.ErrTeamNotInTournament)
		}
	}
	return cmd.TeamIDs, nil
}

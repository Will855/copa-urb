package fixture

import (
	"context"
	"fmt"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
)

// CreateMatch programa un partido manual.
//
// Validaciones:
//   - la fase debe ser valida (vacia = fase regular);
//   - local y visitante deben ser equipos distintos;
//   - ambos equipos deben pertenecer al torneo del partido;
//   - no debe existir ya un partido entre esos equipos en la fase.
//
// El partido nace en SCHEDULED, con marcador a 0 y state_version 1.
func (s *Service) CreateMatch(ctx context.Context, cmd CreateMatchCommand) (domain.Match, error) {
	if cmd.TournamentID == "" {
		return domain.Match{}, contractValidation("tournamentId es obligatorio", "tournamentId")
	}
	if cmd.HomeTeamID == "" || cmd.AwayTeamID == "" {
		return domain.Match{}, contractValidation("homeTeamId y awayTeamId son obligatorios", "homeTeamId")
	}
	if err := domain.ValidatePhase(cmd.Phase); err != nil {
		return domain.Match{}, translateError(err)
	}
	if cmd.HomeTeamID == cmd.AwayTeamID {
		return domain.Match{}, translateError(domain.ErrSameTeam)
	}

	phase := cmd.Phase
	if phase == "" {
		phase = domain.PhaseRegular
	}

	homeTournament, err := s.repo.TeamTournamentID(ctx, cmd.HomeTeamID)
	if err != nil {
		return domain.Match{}, translateError(err)
	}
	awayTournament, err := s.repo.TeamTournamentID(ctx, cmd.AwayTeamID)
	if err != nil {
		return domain.Match{}, translateError(err)
	}
	if err := domain.ValidatePair(cmd.TournamentID, cmd.HomeTeamID, cmd.AwayTeamID, homeTournament, awayTournament); err != nil {
		return domain.Match{}, translateError(err)
	}

	existing, err := s.repo.ListExistingPairs(ctx, cmd.TournamentID, phase)
	if err != nil {
		return domain.Match{}, fmt.Errorf("fixture: no se pudieron listar los partidos existentes: %w", err)
	}
	candidate := domain.Pair{HomeTeamID: cmd.HomeTeamID, AwayTeamID: cmd.AwayTeamID}
	if err := domain.ValidateNoDuplicatePair(existing, candidate); err != nil {
		return domain.Match{}, translateError(err)
	}

	now := s.now()
	scheduledAt := cmd.ScheduledAtUTC.UTC()
	if scheduledAt.IsZero() {
		// Sin fecha indicada el partido se agenda para el instante actual.
		scheduledAt = now
	}
	m := domain.Match{
		TournamentID:       cmd.TournamentID,
		Phase:              phase,
		ScheduledAtUTC:     scheduledAt,
		Status:             domain.StatusScheduled,
		HomeTeamID:         cmd.HomeTeamID,
		AwayTeamID:         cmd.AwayTeamID,
		ClockPeriod:        1,
		ClockIsRunning:     false,
		ClockAccumulatedMS: 0,
		StateVersion:       1,
		CreatedAtUTC:       now,
		UpdatedAtUTC:       now,
	}

	id, err := s.repo.InsertMatch(ctx, m)
	if err != nil {
		return domain.Match{}, fmt.Errorf("fixture: no se pudo insertar el partido: %w", err)
	}
	m.ID = id

	return m, nil
}

package captain

import (
	"context"
	"fmt"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// TeamView es la plantilla del equipo con el estado de inscripcion.
type TeamView struct {
	Team                    domain.Team
	Players                 []domain.Player
	RegistrationDeadlineUTC time.Time
	RegistrationOpen        bool
	MaxPlayers              int
	MinPlayers              int
}

// GetTeamView devuelve la plantilla del equipo y el estado del plazo.
func (s *Service) GetTeamView(ctx context.Context, teamID string) (TeamView, error) {
	team, err := s.repo.FindTeamByID(ctx, teamID)
	if err != nil {
		return TeamView{}, notFound(err, "el equipo no existe")
	}
	players, err := s.repo.ListPlayers(ctx, teamID)
	if err != nil {
		return TeamView{}, err
	}
	rules, err := s.teamRules(ctx, team.TournamentID)
	if err != nil {
		return TeamView{}, err
	}
	return TeamView{
		Team:                    team,
		Players:                 players,
		RegistrationDeadlineUTC: rules.RegistrationDeadlineUTC,
		RegistrationOpen:        !s.clock.NowUTC().After(rules.RegistrationDeadlineUTC),
		MaxPlayers:              rules.MaxPlayers,
		MinPlayers:              rules.MinPlayers,
	}, nil
}

// CreatePlayerInput son los datos de alta de un jugador.
type CreatePlayerInput struct {
	FullName     string
	JerseyNumber int
	IsGoalkeeper bool
}

// AddPlayer inscribe un jugador en la plantilla del equipo.
//
// Valida el plazo de inscripcion, el rango del dorsal, la unicidad del dorsal
// dentro del equipo y el cupo max_players del torneo.
func (s *Service) AddPlayer(ctx context.Context, teamID string, in CreatePlayerInput) (domain.Player, error) {
	team, err := s.repo.FindTeamByID(ctx, teamID)
	if err != nil {
		return domain.Player{}, notFound(err, "el equipo no existe")
	}
	if err := domain.ValidFullName(in.FullName); err != nil {
		return domain.Player{}, err
	}
	if err := domain.ValidJerseyNumber(in.JerseyNumber); err != nil {
		return domain.Player{}, err
	}
	if err := s.checkDeadline(ctx, team.TournamentID); err != nil {
		return domain.Player{}, err
	}

	rules, err := s.teamRules(ctx, team.TournamentID)
	if err != nil {
		return domain.Player{}, err
	}

	players, err := s.repo.ListPlayers(ctx, teamID)
	if err != nil {
		return domain.Player{}, err
	}
	if err := domain.EnsureUniqueJersey(players, in.JerseyNumber, ""); err != nil {
		return domain.Player{}, err
	}
	if len(players) >= rules.MaxPlayers {
		return domain.Player{}, domain.ErrTeamFull(rules.MaxPlayers)
	}

	playerID, err := s.ids.UUID()
	if err != nil {
		return domain.Player{}, fmt.Errorf("captain: no se pudo generar el id del jugador: %w", err)
	}
	now := s.clock.NowUTC()
	player := domain.Player{
		ID:           playerID,
		TournamentID: team.TournamentID,
		TeamID:       team.ID,
		FullName:     normalizeTrim(in.FullName),
		JerseyNumber: in.JerseyNumber,
		IsGoalkeeper: in.IsGoalkeeper,
		IsCaptain:    false,
		CreatedAtUTC: now,
		UpdatedAtUTC: now,
	}

	created, err := s.repo.InsertPlayer(ctx, player)
	if err != nil {
		return domain.Player{}, err
	}
	return created, nil
}

// UpdatePlayerInput son los campos editables de un jugador.
//
// Los punteros nil significan "sin cambios".
type UpdatePlayerInput struct {
	FullName     *string
	JerseyNumber *int
	IsGoalkeeper *bool
	IsCaptain    *bool
}

// UpdatePlayer edita un jugador y transfiere la capitania si se pide.
//
// La transferencia de capitania es atomica: primero se desmarca al capitan
// anterior y despues se marca al nuevo, dentro de la misma transaccion.
func (s *Service) UpdatePlayer(ctx context.Context, teamID, playerID string, in UpdatePlayerInput) (domain.Player, error) {
	team, err := s.repo.FindTeamByID(ctx, teamID)
	if err != nil {
		return domain.Player{}, notFound(err, "el equipo no existe")
	}
	player, err := s.repo.FindPlayerByID(ctx, playerID)
	if err != nil {
		return domain.Player{}, notFound(err, "el jugador no existe")
	}
	if player.TeamID != team.ID {
		return domain.Player{}, contract.NotFound("el jugador no pertenece a este equipo")
	}
	if err := s.checkDeadline(ctx, team.TournamentID); err != nil {
		return domain.Player{}, err
	}

	players, err := s.repo.ListPlayers(ctx, teamID)
	if err != nil {
		return domain.Player{}, err
	}

	if in.FullName != nil {
		if err := domain.ValidFullName(*in.FullName); err != nil {
			return domain.Player{}, err
		}
		player.FullName = normalizeTrim(*in.FullName)
	}
	if in.JerseyNumber != nil {
		if err := domain.ValidJerseyNumber(*in.JerseyNumber); err != nil {
			return domain.Player{}, err
		}
		if err := domain.EnsureUniqueJersey(players, *in.JerseyNumber, player.ID); err != nil {
			return domain.Player{}, err
		}
		player.JerseyNumber = *in.JerseyNumber
	}
	if in.IsGoalkeeper != nil {
		player.IsGoalkeeper = *in.IsGoalkeeper
	}
	player.UpdatedAtUTC = s.clock.NowUTC()

	if in.IsCaptain != nil && *in.IsCaptain && !player.IsCaptain {
		// La transferencia es atomica: desmarca al capitan anterior y
		// marca al nuevo en la misma transaccion (unico capitan por
		// plantilla, indice unico parcial en Postgres).
		if err := s.transferCaptaincy(ctx, teamID, player); err != nil {
			return domain.Player{}, err
		}
		player.IsCaptain = true
		return player, nil
	}

	if in.IsCaptain != nil {
		player.IsCaptain = *in.IsCaptain
	}
	if err := s.repo.UpdatePlayer(ctx, player); err != nil {
		return domain.Player{}, err
	}
	return player, nil
}

// transferCaptaincy desmarca al capitan anterior y marca al nuevo, atomica.
func (s *Service) transferCaptaincy(ctx context.Context, teamID string, player domain.Player) error {
	return s.txm.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.ClearCaptain(txCtx, teamID); err != nil {
			return err
		}
		player.IsCaptain = true
		player.UpdatedAtUTC = s.clock.NowUTC()
		return s.repo.UpdatePlayer(txCtx, player)
	})
}

// DeletePlayer elimina un jugador de la plantilla antes del cierre.
func (s *Service) DeletePlayer(ctx context.Context, teamID, playerID string) error {
	team, err := s.repo.FindTeamByID(ctx, teamID)
	if err != nil {
		return err
	}
	player, err := s.repo.FindPlayerByID(ctx, playerID)
	if err != nil {
		return err
	}
	if player.TeamID != team.ID {
		return contract.NotFound("el jugador no pertenece a este equipo")
	}
	if err := s.checkDeadline(ctx, team.TournamentID); err != nil {
		return err
	}
	return s.repo.DeletePlayer(ctx, playerID)
}

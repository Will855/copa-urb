package captain

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// RedeemInput son los datos que envia un capitan al canjar un token.
type RedeemInput struct {
	Token        string
	TeamName     string
	Urbanization string
	ColorHex     string
	CaptainName  string
	CaptainPIN   string
}

// RedeemOutput es el resultado del canje atomico.
type RedeemOutput struct {
	Team         domain.Team
	Captain      domain.Player
	AccessCode   string
	TournamentID string
}

// maxAccessCodeAttempts acota los reintentos ante colision de codigo.
const maxAccessCodeAttempts = 5

// RedeemInvitation canjea el token y crea equipo + capitan en una sola
// transaccion (docs/04 §6.1).
//
// Secuencia:
//  1. SELECT ... FROM invitations WHERE token = $1 FOR UPDATE -> status AVAILABLE
//  2. conteo de equipos < tournament.max_teams
//  3. UPDATE invitations SET status = 'REDEEMED', redeemed_at_utc = now()
//  4. INSERT INTO teams (captain_pin_hash = Argon2id del PIN)
//  5. INSERT INTO players (..., is_captain = TRUE)
func (s *Service) RedeemInvitation(ctx context.Context, in RedeemInput) (RedeemOutput, error) {
	if err := domain.ValidInvitationToken(in.Token); err != nil {
		return RedeemOutput{}, err
	}
	if err := domain.ValidTeamName(in.TeamName); err != nil {
		return RedeemOutput{}, err
	}
	if err := domain.ValidUrbanization(in.Urbanization); err != nil {
		return RedeemOutput{}, err
	}
	if err := domain.ValidColorHex(in.ColorHex); err != nil {
		return RedeemOutput{}, err
	}
	if err := domain.ValidCaptainName(in.CaptainName); err != nil {
		return RedeemOutput{}, err
	}
	if err := ValidCaptainPIN(in.CaptainPIN, s.pinLength); err != nil {
		return RedeemOutput{}, err
	}

	// El hash se calcula fuera de la transaccion: argon2id es lento y no
	// necesita el estado transaccional.
	pinHash, err := s.hasher.Hash(in.CaptainPIN)
	if err != nil {
		return RedeemOutput{}, fmt.Errorf("captain: no se pudo hashear el PIN: %w", err)
	}

	var out RedeemOutput
	err = s.txm.WithinTx(ctx, func(txCtx context.Context) error {
		inv, err := s.repo.LockInvitationByToken(txCtx, in.Token)
		if err != nil {
			return err
		}
		if inv.Status != domain.InvitationAvailable {
			if inv.Status == domain.InvitationRedeemed {
				return domain.ErrTokenRedeemed()
			}
			return domain.ErrTokenRevoked()
		}

		rules, err := s.rules.GetRules(txCtx, inv.TournamentID)
		if err != nil {
			return fmt.Errorf("captain: no se pudieron leer las reglas del torneo: %w", err)
		}

		teams, err := s.repo.CountTeams(txCtx, inv.TournamentID)
		if err != nil {
			return err
		}
		if teams >= rules.MaxTeams {
			return domain.ErrTournamentFull(rules.MaxTeams)
		}

		if err := s.repo.MarkInvitationRedeemed(txCtx, inv.ID, s.clock.NowUTC()); err != nil {
			return err
		}

		team, err := s.createTeam(txCtx, inv, in, pinHash)
		if err != nil {
			return err
		}

		captain, err := s.createCaptainPlayer(txCtx, team, in.CaptainName)
		if err != nil {
			return err
		}

		out = RedeemOutput{
			Team:         team,
			Captain:      captain,
			AccessCode:   team.AccessCode,
			TournamentID: team.TournamentID,
		}
		return nil
	})
	if err != nil {
		return RedeemOutput{}, err
	}
	return out, nil
}

// createTeam inserta el equipo, reintentando ante colision de codigo.
func (s *Service) createTeam(ctx context.Context, inv domain.Invitation, in RedeemInput, pinHash string) (domain.Team, error) {
	var lastErr error
	for attempt := 0; attempt < maxAccessCodeAttempts; attempt++ {
		accessCode, err := s.ids.AccessCode()
		if err != nil {
			return domain.Team{}, fmt.Errorf("captain: no se pudo generar el codigo de acceso: %w", err)
		}
		teamID, err := s.ids.UUID()
		if err != nil {
			return domain.Team{}, fmt.Errorf("captain: no se pudo generar el id de equipo: %w", err)
		}

		team := domain.Team{
			ID:             teamID,
			TournamentID:   inv.TournamentID,
			InvitationID:   inv.ID,
			Name:           normalizeTrim(in.TeamName),
			Urbanization:   normalizeTrim(in.Urbanization),
			ColorHex:       in.ColorHex,
			CaptainName:    normalizeTrim(in.CaptainName),
			AccessCode:     accessCode,
			CaptainPINHash: pinHash,
			CreatedAtUTC:   s.clock.NowUTC(),
			UpdatedAtUTC:   s.clock.NowUTC(),
		}

		created, err := s.repo.InsertTeam(ctx, team)
		if err == nil {
			return created, nil
		}
		if errors.Is(err, domain.ErrAccessCodeCollision) {
			lastErr = err
			continue
		}
		return domain.Team{}, err
	}
	return domain.Team{}, fmt.Errorf("captain: no se pudo generar un codigo de acceso unico: %w", lastErr)
}

// createCaptainPlayer inserta al capitan inicial como jugador de la plantilla.
func (s *Service) createCaptainPlayer(ctx context.Context, team domain.Team, captainName string) (domain.Player, error) {
	playerID, err := s.ids.UUID()
	if err != nil {
		return domain.Player{}, fmt.Errorf("captain: no se pudo generar el id del jugador: %w", err)
	}

	now := s.clock.NowUTC()
	player := domain.Player{
		ID:           playerID,
		TournamentID: team.TournamentID,
		TeamID:       team.ID,
		FullName:     normalizeTrim(captainName),
		JerseyNumber: 1,
		IsGoalkeeper: false,
		IsCaptain:    true,
		CreatedAtUTC: now,
		UpdatedAtUTC: now,
	}

	created, err := s.repo.InsertPlayer(ctx, player)
	if err != nil {
		return domain.Player{}, err
	}
	return created, nil
}

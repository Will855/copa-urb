package captain

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// LoginInput son las credenciales del capitan: access code o token + PIN.
type LoginInput struct {
	AccessCode string
	Token      string
	PIN        string
}

// LoginOutput es el resultado del login: token de sesion y datos del equipo.
type LoginOutput struct {
	Token        string
	Team         domain.Team
	TournamentID string
}

// Login autentica a un capitan y emite su JWT.
//
// El capitan puede identificarse con su codigo de acceso de equipo o con el
// token de invitacion que canjeo. En ambos casos el PIN de la longitud
// configurada (6 digitos por defecto) es obligatorio.
func (s *Service) Login(ctx context.Context, in LoginInput) (LoginOutput, error) {
	if in.AccessCode == "" && in.Token == "" {
		return LoginOutput{}, contract.Validation("indica el codigo de acceso del equipo o el token de invitacion", nil)
	}
	if err := ValidCaptainPIN(in.PIN, s.pinLength); err != nil {
		return LoginOutput{}, err
	}

	team, err := s.findTeamForLogin(ctx, in)
	if err != nil {
		return LoginOutput{}, err
	}

	if !s.hasher.Verify(team.CaptainPINHash, in.PIN) {
		return LoginOutput{}, contract.Unauthorized("credenciales invalidas")
	}

	token, err := s.tokens.IssueCaptainToken(ctx, team.ID, team.TournamentID)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("captain: no se pudo emitir el token de capitan: %w", err)
	}

	return LoginOutput{Token: token, Team: team, TournamentID: team.TournamentID}, nil
}

// findTeamForLogin localiza el equipo por codigo de acceso o por token.
//
// Para no filtrar que credencial fallo, un recurso inexistente se traduce a
// el mismo error de credenciales invalidas.
func (s *Service) findTeamForLogin(ctx context.Context, in LoginInput) (domain.Team, error) {
	var (
		team domain.Team
		err  error
	)
	if in.AccessCode != "" {
		team, err = s.repo.FindTeamByAccessCode(ctx, in.AccessCode)
	} else {
		team, err = s.repo.FindTeamByInvitationToken(ctx, in.Token)
	}
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Team{}, contract.Unauthorized("credenciales invalidas")
		}
		return domain.Team{}, err
	}
	return team, nil
}

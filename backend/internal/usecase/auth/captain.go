package auth

import (
	"context"
	"fmt"
	"strings"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// CaptainLoginInput son las credenciales de reingreso de un capitan.
type CaptainLoginInput struct {
	// AccessCode es el codigo de equipo entregado en el canje.
	AccessCode string
	// InvitationToken es el token de invitacion con el que se registro.
	InvitationToken string
	// PIN es el PIN numerico de la longitud configurada (6 por defecto)
	// definido en el canje.
	PIN string
}

// CaptainLoginOutput es el token de sesion del capitan.
type CaptainLoginOutput struct {
	AccessToken  string
	TeamID       string
	TournamentID string
	TeamName     string
}

// CaptainLogin autentica a un capitan con su codigo de equipo (o token de
// invitacion) y su PIN.
//
// El JWT emitido queda ligado estrictamente a su team_id y tournament_id.
// El capitan no tiene refresh token: reingresa con su codigo y su PIN.
func (s *Service) CaptainLogin(ctx context.Context, in CaptainLoginInput) (CaptainLoginOutput, error) {
	if err := domainauth.ValidateTeamCredential(in.AccessCode, in.InvitationToken); err != nil {
		return CaptainLoginOutput{}, err
	}
	if err := domainauth.ValidatePIN(in.PIN, s.pinLength); err != nil {
		return CaptainLoginOutput{}, err
	}

	credential, err := s.findCaptainCredential(ctx, in)
	if err != nil {
		return CaptainLoginOutput{}, err
	}
	if !s.hasher.Verify(credential.CaptainPINHash, in.PIN) {
		return CaptainLoginOutput{}, domainauth.ErrInvalidCredentials()
	}

	token, err := s.TokenService.IssueCaptainToken(ctx, credential.TeamID, credential.TournamentID)
	if err != nil {
		return CaptainLoginOutput{}, fmt.Errorf("auth: no se pudo emitir el token de capitan: %w", err)
	}

	return CaptainLoginOutput{
		AccessToken:  token,
		TeamID:       credential.TeamID,
		TournamentID: credential.TournamentID,
		TeamName:     credential.TeamName,
	}, nil
}

// findCaptainCredential localiza el equipo por codigo de acceso o por token
// de invitacion.
//
// Un equipo inexistente se traduce a credenciales invalidas: no se revela
// que credenciales existen.
func (s *Service) findCaptainCredential(ctx context.Context, in CaptainLoginInput) (domainauth.CaptainCredential, error) {
	var (
		credential domainauth.CaptainCredential
		err        error
	)
	if strings.TrimSpace(in.AccessCode) != "" {
		credential, err = s.repo.FindTeamByAccessCode(ctx, strings.TrimSpace(in.AccessCode))
	} else {
		credential, err = s.repo.FindTeamByInvitationToken(ctx, strings.TrimSpace(in.InvitationToken))
	}
	if err != nil {
		if contract.AsAppError(err).Code == contract.ErrNotFound {
			return domainauth.CaptainCredential{}, domainauth.ErrInvalidCredentials()
		}
		return domainauth.CaptainCredential{}, fmt.Errorf("auth: no se pudo leer el equipo: %w", err)
	}
	return credential, nil
}

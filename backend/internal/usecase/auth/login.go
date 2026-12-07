package auth

import (
	"context"
	"fmt"
	"strings"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// LoginInput son las credenciales de un usuario de staff.
type LoginInput struct {
	Email    string
	Password string
}

// LoginOutput es el resultado de un login exitoso.
type LoginOutput struct {
	AccessToken  string
	RefreshToken string
	Role         contract.Role
	UserID       string
	FullName     string
}

// Login autentica a un administrador o arbitro.
//
// La contrasena se verifica con Argon2id contra el hash almacenado; el
// refresh token se emite nuevo en cada login.
func (s *Service) Login(ctx context.Context, in LoginInput) (LoginOutput, error) {
	if err := domainauth.ValidateEmail(in.Email); err != nil {
		return LoginOutput{}, err
	}
	if err := domainauth.ValidatePassword(in.Password); err != nil {
		return LoginOutput{}, err
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		if contract.AsAppError(err).Code == contract.ErrNotFound {
			// Mismo error que una contrasena incorrecta: no se revela
			// que cuentas existen.
			return LoginOutput{}, domainauth.ErrInvalidCredentials()
		}
		return LoginOutput{}, fmt.Errorf("auth: no se pudo leer el usuario: %w", err)
	}
	if !user.IsActive {
		return LoginOutput{}, domainauth.ErrUserInactive()
	}
	if !s.hasher.Verify(user.PasswordHash, in.Password) {
		return LoginOutput{}, domainauth.ErrInvalidCredentials()
	}

	principal := contract.Principal{
		UserID: user.ID,
		Role:   user.Role,
	}
	accessToken, err := s.TokenService.IssueAccessToken(ctx, principal)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("auth: no se pudo emitir el access token: %w", err)
	}
	refreshToken, err := s.TokenService.IssueRefreshToken(ctx, user.ID)
	if err != nil {
		return LoginOutput{}, fmt.Errorf("auth: no se pudo emitir el refresh token: %w", err)
	}

	return LoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Role:         user.Role,
		UserID:       user.ID,
		FullName:     user.FullName,
	}, nil
}

// VerifyAccessToken valida un access token y devuelve su principal.
//
// Es el punto de entrada que usa el middleware de autenticacion.
func (s *Service) VerifyAccessToken(ctx context.Context, token string) (contract.Principal, error) {
	return s.TokenService.VerifyAccessToken(ctx, token)
}

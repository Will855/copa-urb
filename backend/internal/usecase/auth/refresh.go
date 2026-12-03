package auth

import (
	"context"
	"fmt"
	"strings"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// RefreshInput es el refresh token presented por el cliente.
type RefreshInput struct {
	RefreshToken string
}

// RefreshOutput es el resultado de una renovacion de sesion.
type RefreshOutput struct {
	AccessToken  string
	RefreshToken string
	Role         contract.Role
	UserID       string
}

// Refresh rota el refresh token.
//
// El token viejo se revoca en el momento de canjearlo y se emite uno nuevo:
// si un refresh token se filtra, solo sirve una vez y el robo es detectable
// (el segundo canje falla con "revocado").
func (s *Service) Refresh(ctx context.Context, in RefreshInput) (RefreshOutput, error) {
	if strings.TrimSpace(in.RefreshToken) == "" {
		return RefreshOutput{}, contract.Validation("el refresh token es obligatorio", map[string]any{
			"refresh_token": "es obligatorio",
		})
	}

	userID, err := s.TokenService.ConsumeRefreshToken(ctx, in.RefreshToken)
	if err != nil {
		return RefreshOutput{}, err
	}

	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return RefreshOutput{}, fmt.Errorf("auth: no se pudo leer el usuario del refresh token: %w", err)
	}
	if !user.IsActive {
		return RefreshOutput{}, domainauth.ErrUserInactive()
	}

	accessToken, err := s.TokenService.IssueAccessToken(ctx, contract.Principal{
		UserID: user.ID,
		Role:   user.Role,
	})
	if err != nil {
		return RefreshOutput{}, fmt.Errorf("auth: no se pudo emitir el access token: %w", err)
	}
	newRefresh, err := s.TokenService.IssueRefreshToken(ctx, user.ID)
	if err != nil {
		return RefreshOutput{}, fmt.Errorf("auth: no se pudo emitir el refresh token: %w", err)
	}

	return RefreshOutput{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
		Role:         user.Role,
		UserID:       user.ID,
	}, nil
}

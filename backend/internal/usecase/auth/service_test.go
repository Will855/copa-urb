package auth

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// newTestService construye el servicio de autenticacion con reloj fake y la
// longitud de PIN por defecto.
func newTestService(t *testing.T, repo *fakeRepo, clk clock.Clock) *Service {
	t.Helper()
	return newTestServiceWithPINLength(t, repo, clk, domainauth.DefaultPINLength)
}

// newTestServiceWithPINLength construye el servicio con una longitud de PIN
// concreta, como la que fija CAPTAIN_PIN_LENGTH.
func newTestServiceWithPINLength(t *testing.T, repo *fakeRepo, clk clock.Clock, pinLength int) *Service {
	t.Helper()
	hasher := NewArgon2Hasher()
	tokens := newTestTokenService(t, repo, clk)
	return NewService(repo, hasher, tokens, nil, pinLength)
}

// staffUser crea un usuario de staff activo.
func staffUser(t *testing.T, hasher *Argon2Hasher, email, password string) domainauth.User {
	t.Helper()
	hash, err := hasher.Hash(password)
	require.NoError(t, err)
	return domainauth.User{
		ID:           "user-" + email,
		Email:        email,
		FullName:     "Usuario de Prueba",
		PasswordHash: hash,
		Role:         contract.RoleAdmin,
		IsActive:     true,
	}
}

// TestLoginExitoso comprueba el login de un administrador: devuelve access
// token, refresh token y persiste el hash del refresh token.
func TestLoginExitoso(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()

	user := staffUser(t, hasher, "admin@corpo.com", "clave-larga")
	repo.withUser(user)

	svc := newTestService(t, repo, clk)
	out, err := svc.Login(context.Background(), LoginInput{
		Email:    "admin@corpo.com",
		Password: "clave-larga",
	})
	require.NoError(t, err)
	require.NotEmpty(t, out.AccessToken)
	require.NotEmpty(t, out.RefreshToken)
	require.Equal(t, contract.RoleAdmin, out.Role)
	require.Equal(t, user.ID, out.UserID)

	// Solo queda el hash del refresh token en el repositorio.
	require.Equal(t, 1, repo.tokenCount())
	require.Len(t, repo.revokedHashes(), 0)

	principal, err := svc.VerifyAccessToken(context.Background(), out.AccessToken)
	require.NoError(t, err)
	require.Equal(t, contract.RoleAdmin, principal.Role)
	require.Equal(t, user.ID, principal.UserID)
}

// TestLoginCredencialesInvalidas comprueba que un password incorrecto, un
// email inexistente y un email mal formado fallan con Unauthorized.
func TestLoginCredencialesInvalidas(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withUser(staffUser(t, hasher, "admin@corpo.com", "clave-larga"))

	svc := newTestService(t, repo, clk)

	_, err := svc.Login(context.Background(), LoginInput{Email: "admin@corpo.com", Password: "mala"})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)

	_, err = svc.Login(context.Background(), LoginInput{Email: "nadie@corpo.com", Password: "clave-larga"})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)

	_, err = svc.Login(context.Background(), LoginInput{Email: "no-es-un-email", Password: "clave-larga"})
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)

	_, err = svc.Login(context.Background(), LoginInput{Email: "admin@corpo.com", Password: ""})
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

// TestLoginUsuarioInactivo comprueba que un usuario deshabilitado recibe
// Forbidden.
func TestLoginUsuarioInactivo(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()

	user := staffUser(t, hasher, "arbitro@corpo.com", "clave-larga")
	user.IsActive = false
	repo.withUser(user)

	svc := newTestService(t, repo, clk)
	_, err := svc.Login(context.Background(), LoginInput{
		Email:    "arbitro@corpo.com",
		Password: "clave-larga",
	})
	require.Error(t, err)
	require.Equal(t, contract.ErrForbidden, contract.AsAppError(err).Code)
}

// TestRefreshRotaElToken comprueba que al renovar el refresh token viejo
// queda revocado y el nuevo funciona.
func TestRefreshRotaElToken(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withUser(staffUser(t, hasher, "admin@corpo.com", "clave-larga"))

	svc := newTestService(t, repo, clk)
	login, err := svc.Login(context.Background(), LoginInput{
		Email:    "admin@corpo.com",
		Password: "clave-larga",
	})
	require.NoError(t, err)
	require.Equal(t, 1, repo.tokenCount())

	out, err := svc.Refresh(context.Background(), RefreshInput{RefreshToken: login.RefreshToken})
	require.NoError(t, err)
	require.NotEmpty(t, out.AccessToken)
	require.NotEmpty(t, out.RefreshToken)
	require.NotEqual(t, login.RefreshToken, out.RefreshToken)

	// El token viejo queda revocado y el nuevo persistido.
	require.Equal(t, 2, repo.tokenCount())
	require.Len(t, repo.revokedHashes(), 1)

	// El token viejo ya no sirve.
	_, err = svc.Refresh(context.Background(), RefreshInput{RefreshToken: login.RefreshToken})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)

	// El nuevo funciona y sirve para renovar otra vez.
	out2, err := svc.Refresh(context.Background(), RefreshInput{RefreshToken: out.RefreshToken})
	require.NoError(t, err)
	require.NotEmpty(t, out2.AccessToken)
	require.Equal(t, 3, repo.tokenCount())
}

// TestRefreshTokenVencido comprueba que un refresh token caducado se
// rechaza.
func TestRefreshTokenVencido(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withUser(staffUser(t, hasher, "admin@corpo.com", "clave-larga"))

	svc := newTestService(t, repo, clk)
	login, err := svc.Login(context.Background(), LoginInput{
		Email:    "admin@corpo.com",
		Password: "clave-larga",
	})
	require.NoError(t, err)

	clk.Advance(31 * 24 * time.Hour)
	_, err = svc.Refresh(context.Background(), RefreshInput{RefreshToken: login.RefreshToken})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestRefreshSinToken comprueba que un refresh token vacio es un error de
// validacion.
func TestRefreshSinToken(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestService(t, repo, clk)

	_, err := svc.Refresh(context.Background(), RefreshInput{RefreshToken: "  "})
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

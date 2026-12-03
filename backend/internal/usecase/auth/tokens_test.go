package auth

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

const testSecret = "secreto-de-prueba-de-32-caracteres-minimo"

// newTestTokenService construye el servicio de tokens con reloj fake.
func newTestTokenService(t *testing.T, repo *fakeRepo, clk clock.Clock) *TokenService {
	t.Helper()
	return NewTokenService([]byte(testSecret), 15*time.Minute, 30*24*time.Hour, repo, clk, idgen.New())
}

// TestVerifyAccessTokenValido comprueba que un token emitido verifica y
// devuelve el principal con sus claims.
func TestVerifyAccessTokenValido(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	principal := contract.Principal{
		UserID: "user-1",
		Role:   contract.RoleAdmin,
	}
	token, err := svc.IssueAccessToken(context.Background(), principal)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	got, err := svc.VerifyAccessToken(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, principal, got)
}

// TestVerifyAccessTokenExpirado comprueba que un token vencido se rechaza.
func TestVerifyAccessTokenExpirado(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	token, err := svc.IssueAccessToken(context.Background(), contract.Principal{
		UserID: "user-1",
		Role:   contract.RoleReferee,
	})
	require.NoError(t, err)

	// Todavia no ha expirado.
	_, err = svc.VerifyAccessToken(context.Background(), token)
	require.NoError(t, err)

	// Pasados los 15 minutos de vida, el token caduca.
	clk.Advance(16 * time.Minute)
	_, err = svc.VerifyAccessToken(context.Background(), token)
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestVerifyAccessTokenFirmaInvalida comprueba que un token firmado con
// otra clave se rechaza.
func TestVerifyAccessTokenFirmaInvalida(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	otro := NewTokenService([]byte("otra-clave-de-prueba-segura-32-chars"), 15*time.Minute,
		30*24*time.Hour, repo, clk, idgen.New())
	token, err := otro.IssueAccessToken(context.Background(), contract.Principal{
		UserID: "user-1",
		Role:   contract.RoleAdmin,
	})
	require.NoError(t, err)

	_, err = svc.VerifyAccessToken(context.Background(), token)
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestVerifyAccessTokenRolNoSoportado comprueba que un token con un rol
// inventado (firmado con la clave correcta) se rechaza.
func TestVerifyAccessTokenRolNoSoportado(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	now := clk.NowUTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  "user-1",
		"role": "SUPERADMIN",
		"exp":  now.Add(time.Hour).Unix(),
		"iat":  now.Unix(),
		"jti":  "jti-1",
	})
	signed, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)

	_, err = svc.VerifyAccessToken(context.Background(), signed)
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestVerifyAccessTokenCapitanExigeEquipo comprueba que un JWT CAPTAIN sin
// team_id se rechaza: el capitan va atado a su equipo.
func TestVerifyAccessTokenCapitanExigeEquipo(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	now := clk.NowUTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  "",
		"role": string(contract.RoleCaptain),
		"exp":  now.Add(time.Hour).Unix(),
		"iat":  now.Unix(),
		"jti":  "jti-2",
	})
	signed, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)

	_, err = svc.VerifyAccessToken(context.Background(), signed)
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestIssueCaptainToken comprueba que el JWT del capitan queda ligado a su
// equipo y torneo.
func TestIssueCaptainToken(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	token, err := svc.IssueCaptainToken(context.Background(), "team-9", "tor-3")
	require.NoError(t, err)

	principal, err := svc.VerifyAccessToken(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, contract.RoleCaptain, principal.Role)
	require.Equal(t, "team-9", principal.TeamID)
	require.Equal(t, "tor-3", principal.TournamentID)
}

// TestConsumeRefreshTokenRevoca comprueba que el consumo de un refresh
// token lo revoca y devuelve su usuario.
func TestConsumeRefreshTokenRevoca(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	token, err := svc.IssueRefreshToken(context.Background(), "user-1")
	require.NoError(t, err)
	require.Equal(t, 1, repo.tokenCount())

	userID, err := svc.ConsumeRefreshToken(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, "user-1", userID)
	require.Len(t, repo.revokedHashes(), 1)

	// Un segundo consumo falla: el token ya fue revocado.
	_, err = svc.ConsumeRefreshToken(context.Background(), token)
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestConsumeRefreshTokenDesconocido comprueba que un token que no existe
// se rechaza.
func TestConsumeRefreshTokenDesconocido(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	svc := newTestTokenService(t, repo, clk)

	_, err := svc.ConsumeRefreshToken(context.Background(), "token-inexistente")
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestHashRefreshTokenNoEsElToken comprueba que en la base de datos solo
// queda el hash SHA-256 del token.
func TestHashRefreshTokenNoEsElToken(t *testing.T) {
	hash := HashRefreshToken("token-en-claro")
	require.NotEqual(t, "token-en-claro", hash)
	require.Len(t, hash, 64, "es el SHA-256 en hexadecimal")
	require.Equal(t, hash, HashRefreshToken("token-en-claro"))
	require.NotEqual(t, hash, HashRefreshToken("otro-token"))
}

// TestClaimsValidate exige sujeto para los roles de staff.
func TestClaimsValidate(t *testing.T) {
	require.NoError(t, domainauth.Claims{
		Subject: "u-1",
		Role:    contract.RoleAdmin,
	}.Validate())

	require.Error(t, domainauth.Claims{
		Role: contract.RoleAdmin,
	}.Validate())

	require.Error(t, domainauth.Claims{
		Subject: "u-1",
		Role:    contract.RolePublic,
	}.Validate())

	require.NoError(t, domainauth.Claims{
		Role:         contract.RoleCaptain,
		TeamID:       "team-1",
		TournamentID: "tor-1",
	}.Validate())
}

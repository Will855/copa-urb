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

// captainTeam crea un equipo con su PIN hasheado.
func captainTeam(t *testing.T, hasher *Argon2Hasher, accessCode, pin string) domainauth.CaptainCredential {
	t.Helper()
	hash, err := hasher.Hash(pin)
	require.NoError(t, err)
	return domainauth.CaptainCredential{
		TeamID:         "team-" + accessCode,
		TournamentID:   "tor-1",
		TeamName:       "Los Atleticos",
		AccessCode:     accessCode,
		CaptainPINHash: hash,
	}
}

// TestCaptainLoginPINCORRECToOseaCorrecto comprueba el login de capitan
// con el PIN correcto: emite un JWT ligado a su equipo y torneo.
func TestCaptainLoginPINCORRECTo(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()

	team := captainTeam(t, hasher, "ABCD1234", "123456")
	repo.withTeam(team)

	svc := newTestService(t, repo, clk)
	out, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		AccessCode: "ABCD1234",
		PIN:        "123456",
	})
	require.NoError(t, err)
	require.NotEmpty(t, out.AccessToken)
	require.Equal(t, team.TeamID, out.TeamID)
	require.Equal(t, team.TournamentID, out.TournamentID)
	require.Equal(t, team.TeamName, out.TeamName)

	principal, err := svc.VerifyAccessToken(context.Background(), out.AccessToken)
	require.NoError(t, err)
	require.Equal(t, contract.RoleCaptain, principal.Role)
	require.Equal(t, team.TeamID, principal.TeamID)
	require.Equal(t, team.TournamentID, principal.TournamentID)
}

// TestCaptainLoginPINIncorrecto comprueba que un PIN equivocado falla con
// credenciales invalidas.
func TestCaptainLoginPINIncorrecto(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeam(captainTeam(t, hasher, "ABCD1234", "123456"))

	svc := newTestService(t, repo, clk)
	_, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		AccessCode: "ABCD1234",
		PIN:        "654321",
	})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestCaptainLoginEquipoInexistente comprueba que un codigo de equipo
// desconocido falla sin revelar que el equipo no existe.
func TestCaptainLoginEquipoInexistente(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeam(captainTeam(t, hasher, "ABCD1234", "123456"))

	svc := newTestService(t, repo, clk)
	_, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		AccessCode: "NOEXISTE",
		PIN:        "123456",
	})
	require.Error(t, err)
	require.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestCaptainLoginPorTokenDeInvitacion comprueba que el capitan tambien
// puede reingresar con el token de invitacion con el que se registro.
func TestCaptainLoginPorTokenDeInvitacion(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeamByInvitationToken("INV-TORNEO-ABCD1234", captainTeam(t, hasher, "ABCD1234", "123456"))

	svc := newTestService(t, repo, clk)
	out, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		InvitationToken: "INV-TORNEO-ABCD1234",
		PIN:             "123456",
	})
	require.NoError(t, err)
	require.NotEmpty(t, out.AccessToken)
}

// TestCaptainLoginPINInvalido comprueba que un PIN que no es de 6 digitos
// es un error de validacion con detalle por campo.
func TestCaptainLoginPINInvalido(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeam(captainTeam(t, hasher, "ABCD1234", "123456"))

	svc := newTestService(t, repo, clk)
	for _, pin := range []string{"12345", "1234567", "abcdef", "12 456"} {
		_, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
			AccessCode: "ABCD1234",
			PIN:        pin,
		})
		require.Error(t, err, "el PIN %q deberia fallar", pin)
		appErr := contract.AsAppError(err)
		require.Equal(t, contract.ErrValidation, appErr.Code)
		require.Contains(t, appErr.Details, "pin")
	}

	// Sin codigo de equipo ni token de invitacion tampoco se puede entrar.
	_, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{PIN: "123456"})
	require.Error(t, err)
	require.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

// TestCaptainLoginConPINDe8Digitos comprueba que, con CAPTAIN_PIN_LENGTH=8,
// el login de capitan acepta un PIN de 8 digitos y emite su token.
func TestCaptainLoginConPINDe8Digitos(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeam(captainTeam(t, hasher, "ABCD1234", "87654321"))

	svc := newTestServiceWithPINLength(t, repo, clk, 8)
	out, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		AccessCode: "ABCD1234",
		PIN:        "87654321",
	})
	require.NoError(t, err)
	require.NotEmpty(t, out.AccessToken)
	require.Equal(t, "team-ABCD1234", out.TeamID)
}

// TestCaptainLoginPINDe6DigitosConLongitud8 comprueba que, con
// CAPTAIN_PIN_LENGTH=8, un PIN de 6 digitos es un error de validacion cuyo
// mensaje dice la longitud real esperada.
func TestCaptainLoginPINDe6DigitosConLongitud8(t *testing.T) {
	repo := newFakeRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	hasher := NewArgon2Hasher()
	repo.withTeam(captainTeam(t, hasher, "ABCD1234", "87654321"))

	svc := newTestServiceWithPINLength(t, repo, clk, 8)
	_, err := svc.CaptainLogin(context.Background(), CaptainLoginInput{
		AccessCode: "ABCD1234",
		PIN:        "123456",
	})
	require.Error(t, err)
	appErr := contract.AsAppError(err)
	require.Equal(t, contract.ErrValidation, appErr.Code)
	require.Contains(t, appErr.Details, "pin")
	require.Contains(t, appErr.Message, "8 digitos")
}

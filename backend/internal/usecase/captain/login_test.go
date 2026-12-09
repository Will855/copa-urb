package captain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestLogin_SuccessWithAccessCode(t *testing.T) {
	f := newFixture(t)
	team := teamFixture(f)

	out, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: team.AccessCode,
		PIN:        "123456",
	})
	require.NoError(t, err)

	assert.Equal(t, "jwt-capitan", out.Token)
	assert.Equal(t, team.ID, out.Team.ID)
	assert.Equal(t, testTournament, out.TournamentID)
}

func TestLogin_SuccessWithToken(t *testing.T) {
	f := newFixture(t)
	team := teamFixture(f)
	f.repo.addInvitation(domain.Invitation{
		ID:           "inv-1",
		TournamentID: testTournament,
		Token:        testToken,
		Status:       domain.InvitationRedeemed,
	})

	out, err := f.svc.Login(context.Background(), LoginInput{
		Token: testToken,
		PIN:   "123456",
	})
	require.NoError(t, err)
	assert.Equal(t, team.ID, out.Team.ID)
}

func TestLogin_WrongPIN(t *testing.T) {
	f := newFixture(t)
	team := teamFixture(f)

	_, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: team.AccessCode,
		PIN:        "000000",
	})
	require.Error(t, err)
	assert.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

// TestLogin_SuccessWithPINDe8Digitos comprueba que, con CAPTAIN_PIN_LENGTH=8,
// el login de capitan acepta un PIN de 8 digitos.
func TestLogin_SuccessWithPINDe8Digitos(t *testing.T) {
	f := newFixtureWithPINLength(t, 8)
	f.repo.addTeam(domain.Team{
		ID:             testTeamID,
		TournamentID:   testTournament,
		Name:           "Los Bosques FC",
		AccessCode:     "ABCD1234",
		CaptainPINHash: "hash:87654321",
	})

	out, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: "ABCD1234",
		PIN:        "87654321",
	})
	require.NoError(t, err)
	assert.Equal(t, "jwt-capitan", out.Token)
}

// TestLogin_PINDe6DigitosConLongitud8 comprueba que, con
// CAPTAIN_PIN_LENGTH=8, un PIN de 6 digitos es un error de validacion con la
// longitud real en el mensaje.
func TestLogin_PINDe6DigitosConLongitud8(t *testing.T) {
	f := newFixtureWithPINLength(t, 8)
	team := teamFixture(f)

	_, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: team.AccessCode,
		PIN:        "123456",
	})
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, ae.Code)
	assert.Contains(t, ae.Message, "8 digitos")
}

func TestLogin_UnknownAccessCode(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: "NOPE0000",
		PIN:        "123456",
	})
	require.Error(t, err)
	assert.Equal(t, contract.ErrUnauthorized, contract.AsAppError(err).Code)
}

func TestLogin_MissingCredentials(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Login(context.Background(), LoginInput{PIN: "123456"})
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestLogin_InvalidPINFormat(t *testing.T) {
	f := newFixture(t)
	team := teamFixture(f)

	_, err := f.svc.Login(context.Background(), LoginInput{
		AccessCode: team.AccessCode,
		PIN:        "abc",
	})
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

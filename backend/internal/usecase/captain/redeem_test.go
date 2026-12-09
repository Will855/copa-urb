package captain

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

const (
	testToken      = "INV-BOSQUE-1A2B3C4D"
	testTournament = "11111111-1111-1111-1111-111111111111"
	testTeamID     = "22222222-2222-2222-2222-222222222222"
)

// baseTime es el instante base de los tests.
var baseTime = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

// fixture arma un servicio de capitan con fakes.
type fixture struct {
	svc    *Service
	repo   *fakeRepo
	txm    *fakeTxManager
	rules  *fakeRulesProvider
	issuer *fakeTokenIssuer
	clock  *clock.Fake
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureWithPINLength(t, domainauth.DefaultPINLength)
}

// newFixtureWithPINLength arma el servicio con una longitud de PIN concreta,
// como la que fija CAPTAIN_PIN_LENGTH.
func newFixtureWithPINLength(t *testing.T, pinLength int) *fixture {
	t.Helper()

	repo := newFakeRepo()
	txm := &fakeTxManager{}
	rules := &fakeRulesProvider{rules: Rules{
		MaxTeams:                8,
		MaxPlayers:              12,
		MinPlayers:              5,
		RegistrationDeadlineUTC: baseTime.Add(24 * time.Hour),
	}}
	issuer := &fakeTokenIssuer{token: "jwt-capitan"}
	clk := clock.NewFake(baseTime)

	svc := NewService(repo, rules, issuer, fakeHasher{}, txm, idgen.New(), clk, pinLength)
	return &fixture{svc: svc, repo: repo, txm: txm, rules: rules, issuer: issuer, clock: clk}
}

// availableInvitation crea una invitacion disponible de prueba.
func availableInvitation() domain.Invitation {
	return domain.Invitation{
		ID:           "inv-1",
		TournamentID: testTournament,
		Token:        testToken,
		Urbanization: "Los Bosques",
		Status:       domain.InvitationAvailable,
		CreatedAtUTC: baseTime,
	}
}

// validRedeemInput son los datos de canje validos.
func validRedeemInput() RedeemInput {
	return RedeemInput{
		Token:        testToken,
		TeamName:     "Los Bosques FC",
		Urbanization: "Los Bosques",
		ColorHex:     "#10b981",
		CaptainName:  "Ana Perez",
		CaptainPIN:   "123456",
	}
}

func TestRedeemInvitation_Success(t *testing.T) {
	f := newFixture(t)
	f.repo.addInvitation(availableInvitation())

	out, err := f.svc.RedeemInvitation(context.Background(), validRedeemInput())
	require.NoError(t, err)

	assert.Equal(t, testTournament, out.Team.TournamentID)
	assert.Equal(t, "Los Bosques FC", out.Team.Name)
	assert.Equal(t, "Ana Perez", out.Team.CaptainName)
	assert.NotEmpty(t, out.AccessCode)
	assert.Equal(t, "hash:123456", out.Team.CaptainPINHash)

	// El capitan inicial queda como jugador con is_captain = true.
	assert.True(t, out.Captain.IsCaptain)
	assert.Equal(t, out.Team.ID, out.Captain.TeamID)

	// La invitacion quedo canjeada.
	assert.Equal(t, domain.InvitationRedeemed, f.repo.invitations[testToken].Status)
	assert.Equal(t, 1, f.repo.markRedeemedCalls)
	assert.Equal(t, 1, f.txm.calls)
}

// TestRedeemInvitation_PINDe8Digitos comprueba que, con CAPTAIN_PIN_LENGTH=8,
// el canje acepta un PIN de 8 digitos.
func TestRedeemInvitation_PINDe8Digitos(t *testing.T) {
	f := newFixtureWithPINLength(t, 8)
	f.repo.addInvitation(availableInvitation())

	in := validRedeemInput()
	in.CaptainPIN = "87654321"

	out, err := f.svc.RedeemInvitation(context.Background(), in)
	require.NoError(t, err)
	assert.Equal(t, "hash:87654321", out.Team.CaptainPINHash)
}

// TestRedeemInvitation_PINDe6DigitosConLongitud8 comprueba que, con
// CAPTAIN_PIN_LENGTH=8, un PIN de 6 digitos se rechaza y el mensaje dice la
// longitud real esperada.
func TestRedeemInvitation_PINDe6DigitosConLongitud8(t *testing.T) {
	f := newFixtureWithPINLength(t, 8)
	f.repo.addInvitation(availableInvitation())

	in := validRedeemInput()
	in.CaptainPIN = "123456"

	_, err := f.svc.RedeemInvitation(context.Background(), in)
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, ae.Code)
	assert.Contains(t, ae.Message, "8 digitos")
	assert.Equal(t, 0, f.txm.calls)
}

func TestRedeemInvitation_AlreadyRedeemed(t *testing.T) {
	f := newFixture(t)
	inv := availableInvitation()
	inv.Status = domain.InvitationRedeemed
	f.repo.addInvitation(inv)

	_, err := f.svc.RedeemInvitation(context.Background(), validRedeemInput())
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Equal(t, 0, f.repo.markRedeemedCalls)
}

func TestRedeemInvitation_Revoked(t *testing.T) {
	f := newFixture(t)
	inv := availableInvitation()
	inv.Status = domain.InvitationRevoked
	f.repo.addInvitation(inv)

	_, err := f.svc.RedeemInvitation(context.Background(), validRedeemInput())
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Equal(t, 0, f.repo.markRedeemedCalls)
}

func TestRedeemInvitation_TournamentFull(t *testing.T) {
	f := newFixture(t)
	f.repo.addInvitation(availableInvitation())
	f.repo.countTeams = 8
	f.rules.rules.MaxTeams = 8

	_, err := f.svc.RedeemInvitation(context.Background(), validRedeemInput())
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Contains(t, ae.Message, "maximo de 8 equipos")
	assert.Equal(t, 0, f.repo.markRedeemedCalls)
}

func TestRedeemInvitation_InvalidPIN(t *testing.T) {
	cases := []struct {
		name string
		pin  string
	}{
		{"vacio", ""},
		{"corto", "12345"},
		{"largo", "1234567"},
		{"no numerico", "12a456"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.repo.addInvitation(availableInvitation())

			in := validRedeemInput()
			in.CaptainPIN = tc.pin

			_, err := f.svc.RedeemInvitation(context.Background(), in)
			require.Error(t, err)

			ae := contract.AsAppError(err)
			assert.Equal(t, contract.ErrValidation, ae.Code)
			assert.Equal(t, 0, f.txm.calls)
		})
	}
}

func TestRedeemInvitation_InvalidTokenFormat(t *testing.T) {
	f := newFixture(t)

	in := validRedeemInput()
	in.Token = "TOKEN-MALFORMADO"

	_, err := f.svc.RedeemInvitation(context.Background(), in)
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestRedeemInvitation_InvalidColorHex(t *testing.T) {
	f := newFixture(t)

	in := validRedeemInput()
	in.ColorHex = "verde"

	_, err := f.svc.RedeemInvitation(context.Background(), in)
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestRedeemInvitation_TokenNotFound(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.RedeemInvitation(context.Background(), validRedeemInput())
	require.Error(t, err)
	assert.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

package roster

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidInvitationToken(t *testing.T) {
	cases := []struct {
		name  string
		token string
		valid bool
	}{
		{"formato canonico", "INV-BOSQUE-1A2B3C4D", true},
		{"slug con guiones", "INV-LOS-BOSQUES-1A2B3C4D", true},
		{"sin prefijo", "BOSQUE-1A2B3C4D", false},
		{"hex corto", "INV-BOSQUE-1A2B3C4", false},
		{"hex en minusculas", "INV-BOSQUE-1a2b3c4d", false},
		{"prefijo con guion bajo", "INV-BOS_QUE-1A2B3C4D", false},
		{"vacio", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidInvitationToken(tc.token)
			if tc.valid {
				require.NoError(t, err)
				assert.True(t, IsInvitationToken(tc.token))
			} else {
				require.Error(t, err)
				assert.False(t, IsInvitationToken(tc.token))
			}
		})
	}
}

func TestValidColorHex(t *testing.T) {
	require.NoError(t, ValidColorHex("#10b981"))
	require.NoError(t, ValidColorHex("#FFFFFF"))
	require.Error(t, ValidColorHex("10b981"))
	require.Error(t, ValidColorHex("#10b98"))
	require.Error(t, ValidColorHex("#10b9811"))
	require.Error(t, ValidColorHex("#zzzzzz"))
}

func TestValidTeamFields(t *testing.T) {
	require.NoError(t, ValidTeamName("Los Bosques"))
	require.Error(t, ValidTeamName("   "))
	require.NoError(t, ValidUrbanization("Los Bosques"))
	require.Error(t, ValidUrbanization(""))
	require.NoError(t, ValidCaptainName("Ana"))
	require.Error(t, ValidCaptainName(""))
}

func TestValidJerseyNumber(t *testing.T) {
	require.NoError(t, ValidJerseyNumber(1))
	require.NoError(t, ValidJerseyNumber(99))
	require.NoError(t, ValidJerseyNumber(50))
	require.Error(t, ValidJerseyNumber(0))
	require.Error(t, ValidJerseyNumber(100))
	require.Error(t, ValidJerseyNumber(-1))
}

func TestEnsureUniqueJersey(t *testing.T) {
	players := []Player{
		{ID: "p1", JerseyNumber: 7},
		{ID: "p2", JerseyNumber: 10},
	}

	require.NoError(t, EnsureUniqueJersey(players, 3, ""))
	require.Error(t, EnsureUniqueJersey(players, 7, ""))
	// Excluir al propio jugador permite conservar su dorsal.
	require.NoError(t, EnsureUniqueJersey(players, 7, "p1"))
}

func TestEnsureSingleCaptain(t *testing.T) {
	players := []Player{
		{ID: "p1", IsCaptain: true},
		{ID: "p2"},
	}

	require.NoError(t, EnsureSingleCaptain(players, Player{ID: "p2", IsCaptain: false}))
	require.Error(t, EnsureSingleCaptain(players, Player{ID: "p2", IsCaptain: true}))
	require.NoError(t, EnsureSingleCaptain(players, Player{ID: "p1", IsCaptain: true}))
}

func TestInvitationTransitions(t *testing.T) {
	available := Invitation{Status: InvitationAvailable}

	redeemed, err := available.Redeem()
	require.NoError(t, err)
	assert.Equal(t, InvitationRedeemed, redeemed.Status)

	_, err = redeemed.Redeem()
	require.Error(t, err)

	revoked, err := available.Revoke()
	require.NoError(t, err)
	assert.Equal(t, InvitationRevoked, revoked.Status)

	_, err = revoked.Redeem()
	require.Error(t, err)

	_, err = redeemed.Revoke()
	require.Error(t, err)
}

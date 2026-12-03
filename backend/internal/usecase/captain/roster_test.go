package captain

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// teamFixture crea un equipo con su capitan ya registrado.
func teamFixture(f *fixture) domain.Team {
	team := domain.Team{
		ID:             testTeamID,
		TournamentID:   testTournament,
		InvitationID:   "inv-1",
		Name:           "Los Bosques FC",
		Urbanization:   "Los Bosques",
		ColorHex:       "#10b981",
		CaptainName:    "Ana Perez",
		AccessCode:     "ABCD1234",
		CaptainPINHash: "hash:123456",
		CreatedAtUTC:   baseTime,
		UpdatedAtUTC:   baseTime,
	}
	f.repo.addTeam(team)
	f.repo.addPlayer(domain.Player{
		ID:           "p-captain",
		TournamentID: testTournament,
		TeamID:       testTeamID,
		FullName:     "Ana Perez",
		JerseyNumber: 1,
		IsCaptain:    true,
	})
	return team
}

func TestAddPlayer_Success(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)

	player, err := f.svc.AddPlayer(context.Background(), testTeamID, CreatePlayerInput{
		FullName:     "Luis Gomez",
		JerseyNumber: 5,
		IsGoalkeeper: true,
	})
	require.NoError(t, err)

	assert.Equal(t, "Luis Gomez", player.FullName)
	assert.Equal(t, 5, player.JerseyNumber)
	assert.True(t, player.IsGoalkeeper)
	assert.False(t, player.IsCaptain)
	assert.Equal(t, testTeamID, player.TeamID)
}

func TestAddPlayer_DeadlineExceeded(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.clock.Advance(48 * time.Hour)

	_, err := f.svc.AddPlayer(context.Background(), testTeamID, CreatePlayerInput{
		FullName:     "Luis Gomez",
		JerseyNumber: 5,
	})
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrRegistrationClosed, ae.Code)
	assert.Equal(t, 403, ae.HTTPStatus())
}

func TestAddPlayer_DuplicateJersey(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)

	_, err := f.svc.AddPlayer(context.Background(), testTeamID, CreatePlayerInput{
		FullName:     "Otro",
		JerseyNumber: 1,
	})
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Contains(t, ae.Message, "dorsal 1")
}

func TestAddPlayer_JerseyOutOfRange(t *testing.T) {
	for _, number := range []int{0, 100, -5} {
		f := newFixture(t)
		teamFixture(f)

		_, err := f.svc.AddPlayer(context.Background(), testTeamID, CreatePlayerInput{
			FullName:     "Luis",
			JerseyNumber: number,
		})
		require.Error(t, err)
		assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
	}
}

func TestAddPlayer_TeamFull(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.rules.rules.MaxPlayers = 1

	_, err := f.svc.AddPlayer(context.Background(), testTeamID, CreatePlayerInput{
		FullName:     "Luis",
		JerseyNumber: 5,
	})
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Contains(t, ae.Message, "maximo de 1 jugadores")
}

func TestUpdatePlayer_TransferCaptaincy(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.repo.addPlayer(domain.Player{
		ID:           "p-nuevo",
		TournamentID: testTournament,
		TeamID:       testTeamID,
		FullName:     "Luis Gomez",
		JerseyNumber: 7,
	})

	isCaptain := true
	player, err := f.svc.UpdatePlayer(context.Background(), testTeamID, "p-nuevo", UpdatePlayerInput{
		IsCaptain: &isCaptain,
	})
	require.NoError(t, err)

	assert.True(t, player.IsCaptain)

	// El capitan anterior quedo des,marcado de forma atomica.
	previous, err := f.repo.FindPlayerByID(context.Background(), "p-captain")
	require.NoError(t, err)
	assert.False(t, previous.IsCaptain)

	// La operacion fue atomica: una transaccion con ClearCaptain + Update.
	assert.Equal(t, 1, f.repo.clearCaptainCalls)
	assert.Equal(t, []string{testTeamID}, f.repo.clearedTeams)
	assert.Equal(t, 1, f.txm.calls)
}

func TestUpdatePlayer_SingleCaptainPerTeam(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.repo.addPlayer(domain.Player{
		ID:           "p-nuevo",
		TournamentID: testTournament,
		TeamID:       testTeamID,
		FullName:     "Luis Gomez",
		JerseyNumber: 7,
	})

	// La plantilla nunca puede tener dos capitanes: el dominio lo rechaza
	// y la transferencia atomica desmarca al anterior.
	players, err := f.repo.ListPlayers(context.Background(), testTeamID)
	require.NoError(t, err)
	require.Error(t, domain.EnsureSingleCaptain(players, domain.Player{ID: "p-nuevo", IsCaptain: true}))

	isCaptain := true
	_, err = f.svc.UpdatePlayer(context.Background(), testTeamID, "p-nuevo", UpdatePlayerInput{
		IsCaptain: &isCaptain,
	})
	require.NoError(t, err)

	players, err = f.repo.ListPlayers(context.Background(), testTeamID)
	require.NoError(t, err)
	captains := 0
	for _, p := range players {
		if p.IsCaptain {
			captains++
		}
	}
	assert.Equal(t, 1, captains)
}

func TestUpdatePlayer_EditFields(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.repo.addPlayer(domain.Player{
		ID:           "p-nuevo",
		TournamentID: testTournament,
		TeamID:       testTeamID,
		FullName:     "Luis",
		JerseyNumber: 7,
	})

	name := "Luis Gomez"
	number := 8
	player, err := f.svc.UpdatePlayer(context.Background(), testTeamID, "p-nuevo", UpdatePlayerInput{
		FullName:     &name,
		JerseyNumber: &number,
	})
	require.NoError(t, err)

	assert.Equal(t, "Luis Gomez", player.FullName)
	assert.Equal(t, 8, player.JerseyNumber)
}

func TestUpdatePlayer_DeadlineExceeded(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.clock.Advance(48 * time.Hour)

	name := "Luis"
	_, err := f.svc.UpdatePlayer(context.Background(), testTeamID, "p-captain", UpdatePlayerInput{
		FullName: &name,
	})
	require.Error(t, err)
	assert.Equal(t, contract.ErrRegistrationClosed, contract.AsAppError(err).Code)
}

func TestDeletePlayer_Success(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.repo.addPlayer(domain.Player{
		ID:           "p-borrable",
		TournamentID: testTournament,
		TeamID:       testTeamID,
		FullName:     "Temporal",
		JerseyNumber: 9,
	})

	require.NoError(t, f.svc.DeletePlayer(context.Background(), testTeamID, "p-borrable"))

	_, err := f.repo.FindPlayerByID(context.Background(), "p-borrable")
	require.Error(t, err)
}

func TestDeletePlayer_DeadlineExceeded(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.clock.Advance(48 * time.Hour)

	err := f.svc.DeletePlayer(context.Background(), testTeamID, "p-captain")
	require.Error(t, err)
	assert.Equal(t, contract.ErrRegistrationClosed, contract.AsAppError(err).Code)
}

func TestGetTeamView(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)

	view, err := f.svc.GetTeamView(context.Background(), testTeamID)
	require.NoError(t, err)

	assert.Equal(t, "Los Bosques FC", view.Team.Name)
	assert.Len(t, view.Players, 1)
	assert.True(t, view.RegistrationOpen)
	assert.Equal(t, 12, view.MaxPlayers)
}

func TestGetTeamView_RegistrationClosed(t *testing.T) {
	f := newFixture(t)
	teamFixture(f)
	f.clock.Advance(48 * time.Hour)

	view, err := f.svc.GetTeamView(context.Background(), testTeamID)
	require.NoError(t, err)
	assert.False(t, view.RegistrationOpen)
}

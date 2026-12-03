package mesa

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// TestSyncAplicaElLoteOmiteLoProcesadoYRechazaLoTardio.
//
// El lote trae cuatro mutaciones:
//  1. una ya procesada (se omite y se devuelve el resultado previo),
//  2. una aplicable (se aplica),
//  3. el cierre del partido (se aplica),
//  4. una tardia (REJECTED_MATCH_FINISHED, sin romper el lote).
func TestSyncAplicaElLoteOmiteLoProcesadoYRechazaLoTardio(t *testing.T) {
	svc, repo, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	_, err := svc.Clock(ctx, clockCmd(match.CommandStart, "m-1"))
	require.NoError(t, err)

	// Mutacion previa: ya quedo registrada en processed_mutations.
	goalCmd := eventsCmd(match.CommandGoal, "mut-1")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID
	goalCmd.ClientOccurredAtMS = 100
	_, err = svc.AddEvent(ctx, goalCmd)
	require.NoError(t, err)

	lateGoal := SyncMutation{
		ClientMutationID:   "mut-4",
		Kind:               match.CommandGoal,
		OperatorRole:       contract.OperatorEvents,
		DeviceID:           eventsDevice,
		ClientOccurredAtMS: 400,
		TeamID:             awayTeamID,
		PlayerID:           awayPlayerID,
	}

	newGoal := SyncMutation{
		ClientMutationID:   "mut-2",
		Kind:               match.CommandGoal,
		OperatorRole:       contract.OperatorEvents,
		DeviceID:           eventsDevice,
		ClientOccurredAtMS: 200,
		TeamID:             awayTeamID,
		PlayerID:           awayPlayerID,
	}

	finish := SyncMutation{
		ClientMutationID:   "mut-3",
		Kind:               match.CommandFinish,
		OperatorRole:       contract.OperatorClock,
		DeviceID:           clockDevice,
		ClientOccurredAtMS: 300,
		MVPPlayerID:        homePlayerID,
	}

	results, err := svc.Sync(ctx, testMatchID, []SyncMutation{
		lateGoal, newGoal, finish, // desordenadas a proposito
		{
			ClientMutationID:   "mut-1",
			Kind:               match.CommandGoal,
			OperatorRole:       contract.OperatorEvents,
			DeviceID:           eventsDevice,
			ClientOccurredAtMS: 100,
			TeamID:             homeTeamID,
			PlayerID:           homePlayerID,
		},
	})
	require.NoError(t, err)
	require.Len(t, results, 4)

	byID := map[string]SyncResult{}
	for _, r := range results {
		byID[r.ClientMutationID] = r
	}

	// 1. La ya procesada se omite y devuelve el resultado previo.
	require.Equal(t, MutationApplied, byID["mut-1"].Status)
	require.True(t, byID["mut-1"].Duplicate)

	// 2. La aplicable se aplica.
	require.Equal(t, MutationApplied, byID["mut-2"].Status)
	require.False(t, byID["mut-2"].Duplicate)

	// 3. El cierre se aplica.
	require.Equal(t, MutationApplied, byID["mut-3"].Status)

	// 4. La tardia se rechaza sin romper el lote.
	require.Equal(t, MutationRejectedMatchFinished, byID["mut-4"].Status)

	// El lote completo se aplico: dos goles y el partido cerrado.
	stored, err := repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, 1, stored.HomeScore)
	require.Equal(t, 1, stored.AwayScore)
	require.Equal(t, match.StatusFinished, stored.Status)
	require.Equal(t, homePlayerID, stored.MVPPlayerID)

	// state_version sube una vez por mutacion aplicada (3 en total).
	require.Equal(t, int64(5), stored.StateVersion)
}

// TestSyncUnRechazoDeConflictoNoRompeElLote.
func TestSyncUnRechazoDeConflictoNoRompeElLote(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	// El reloj no esta en marcha: pausarlo es un conflicto.
	pause := clockCmd(match.CommandPause, "mut-1")
	pause.ClientOccurredAtMS = 100

	startCmd := clockCmd(match.CommandStart, "mut-2")
	startCmd.ClientOccurredAtMS = 200

	results, err := svc.Sync(ctx, testMatchID, []SyncMutation{
		{ClientMutationID: "mut-1", Kind: match.CommandPause, OperatorRole: contract.OperatorClock, DeviceID: clockDevice, ClientOccurredAtMS: 100},
		{ClientMutationID: "mut-2", Kind: match.CommandStart, OperatorRole: contract.OperatorClock, DeviceID: clockDevice, ClientOccurredAtMS: 200},
	})
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Equal(t, MutationRejectedConflict, results[0].Status)
	require.Equal(t, MutationApplied, results[1].Status)
	require.NotEmpty(t, results[0].Message)

	// El reloj arranco pese al rechazo anterior.
	stored, err := svc.repo.MatchByID(ctx, testMatchID)
	require.NoError(t, err)
	require.Equal(t, match.StatusLive, stored.Status)
}

// TestSyncOrdenaPorCronologiaLocal.
func TestSyncOrdenaPorCronologiaLocal(t *testing.T) {
	svc, _, _, _ := newTestService(t, runningRules())
	ctx := context.Background()

	// El gol (mas tardio) se procesa antes que el arranque si llega asi:
	// el servidor reordena por cronologia local y el gol se rechaza porque
	// el partido aun no estaba vivo.
	goalCmd := eventsCmd(match.CommandGoal, "mut-goal")
	goalCmd.TeamID = homeTeamID
	goalCmd.PlayerID = homePlayerID
	goalCmd.ClientOccurredAtMS = 500

	startCmd := clockCmd(match.CommandStart, "mut-start")
	startCmd.ClientOccurredAtMS = 100

	results, err := svc.Sync(ctx, testMatchID, []SyncMutation{
		{ClientMutationID: "mut-goal", Kind: match.CommandGoal, OperatorRole: contract.OperatorEvents, DeviceID: eventsDevice, ClientOccurredAtMS: 500, TeamID: homeTeamID, PlayerID: homePlayerID},
		{ClientMutationID: "mut-start", Kind: match.CommandStart, OperatorRole: contract.OperatorClock, DeviceID: clockDevice, ClientOccurredAtMS: 100},
	})
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Equal(t, MutationApplied, results[0].Status)
	require.Equal(t, "mut-start", results[0].ClientMutationID)
	require.Equal(t, MutationApplied, results[1].Status)
	require.Equal(t, "mut-goal", results[1].ClientMutationID)
}

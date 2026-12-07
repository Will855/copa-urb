package fixture

import (
	"context"
	"testing"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// liveMatch construye un partido LIVE con el reloj en marcha.
func liveMatch(now time.Time) domain.Match {
	started := now.Add(-5 * time.Minute)
	return domain.Match{
		ID:                 "m-live",
		TournamentID:       "tor1",
		Phase:              domain.PhaseRegular,
		ScheduledAtUTC:     now,
		Status:             domain.StatusLive,
		HomeTeamID:         "t1",
		AwayTeamID:         "t2",
		ClockPeriod:        1,
		ClockIsRunning:     true,
		ClockStartedAtUTC:  &started,
		ClockAccumulatedMS: 1000,
		StateVersion:       7,
		CreatedAtUTC:       now,
		UpdatedAtUTC:       now,
	}
}

// TestOverrideLiveAFinishedDetieneElReloj es el caso critico: al pasar de
// LIVE a FINISHED el reloj queda coherente con el CHECK de la base
// (clock_is_running=false implica clock_started_at_utc NULL) y se registra
// el evento de auditoria ADMIN_OVERRIDE.
func TestOverrideLiveAFinishedDetieneElReloj(t *testing.T) {
	repo := newFakeRepo()
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	repo.matches["m-live"] = liveMatch(now)

	svc := newTestService(repo, clock.NewFake(now))

	finished := domain.StatusFinished
	home, away := 3, 2
	m, err := svc.OverrideMatch(context.Background(), "m-live", OverrideCommand{
		HomeScore: &home,
		AwayScore: &away,
		Status:    &finished,
		Reason:    "correccion del acta",
	}, "admin-1")
	require.NoError(t, err)

	// Estado corregido.
	assert.Equal(t, domain.StatusFinished, m.Status)
	assert.Equal(t, 3, m.HomeScore)
	assert.Equal(t, 2, m.AwayScore)

	// Reloj coherente con chk_clock_consistency.
	assert.False(t, m.ClockIsRunning)
	assert.Nil(t, m.ClockStartedAtUTC)

	// state_version incrementado.
	assert.Equal(t, int64(8), m.StateVersion)

	// Auditoria registrada.
	require.Len(t, repo.events, 1)
	ev := repo.events[0]
	assert.Equal(t, domain.EventTypeAdminOverride, ev.EventType)
	assert.Equal(t, "m-live", ev.MatchID)
	require.NotNil(t, ev.RecordedByUserID)
	assert.Equal(t, "admin-1", *ev.RecordedByUserID)

	// El tiempo consumido se conserva en el acumulado, nunca se pierde.
	assert.Equal(t, int64(1000+5*60*1000), m.ClockAccumulatedMS)
}

// TestOverrideLiveAMismoEstadoMantieneElReloj verifica que corregir solo el
// marcador de un partido LIVE no detiene el reloj.
func TestOverrideLiveAMismoEstadoMantieneElReloj(t *testing.T) {
	repo := newFakeRepo()
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	repo.matches["m-live"] = liveMatch(now)

	svc := newTestService(repo, clock.NewFake(now))

	home := 1
	m, err := svc.OverrideMatch(context.Background(), "m-live", OverrideCommand{
		HomeScore: &home,
	}, "admin-1")
	require.NoError(t, err)

	assert.Equal(t, domain.StatusLive, m.Status)
	assert.True(t, m.ClockIsRunning)
	require.NotNil(t, m.ClockStartedAtUTC)
	assert.Equal(t, int64(8), m.StateVersion)
}

// TestOverrideEstadoInvalido verifica que se rechaza un estado desconocido.
func TestOverrideEstadoInvalido(t *testing.T) {
	repo := newFakeRepo()
	now := time.Now()
	repo.matches["m-live"] = liveMatch(now)

	svc := newTestService(repo, clock.NewFake(now))

	bad := domain.Status("CANCELLED")
	_, err := svc.OverrideMatch(context.Background(), "m-live", OverrideCommand{
		Status: &bad,
	}, "admin-1")
	require.Error(t, err)
}

// TestOverrideMarcadorNegativo verifica la validacion del marcador.
func TestOverrideMarcadorNegativo(t *testing.T) {
	repo := newFakeRepo()
	now := time.Now()
	repo.matches["m-live"] = liveMatch(now)

	svc := newTestService(repo, clock.NewFake(now))

	neg := -1
	_, err := svc.OverrideMatch(context.Background(), "m-live", OverrideCommand{
		HomeScore: &neg,
	}, "admin-1")
	require.Error(t, err)
}

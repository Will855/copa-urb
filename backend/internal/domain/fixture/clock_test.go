package fixture

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStopClockConsolidaElTiempo verifies que al parar el reloj el tiempo
// ya consumido se conserva en el acumulado y clock_started_at_utc queda NULL.
func TestStopClockConsolidaElTiempo(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	started := now.Add(-90 * time.Second)

	m := Match{
		ClockIsRunning:     true,
		ClockStartedAtUTC:  &started,
		ClockAccumulatedMS: 1000,
	}
	StopClock(&m, now)

	assert.False(t, m.ClockIsRunning)
	assert.Nil(t, m.ClockStartedAtUTC)
	assert.Equal(t, int64(1000+90*1000), m.ClockAccumulatedMS)
}

// TestStopClockSinArranque verifica que parar un reloj ya parado es inocuo.
func TestStopClockSinArranque(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

	m := Match{ClockIsRunning: false, ClockAccumulatedMS: 500}
	StopClock(&m, now)

	assert.False(t, m.ClockIsRunning)
	assert.Nil(t, m.ClockStartedAtUTC)
	assert.Equal(t, int64(500), m.ClockAccumulatedMS)
}

// TestStopClockNuncaReduceElAcumulado verifica que el acumulado solo crece.
func TestStopClockNuncaReduceElAcumulado(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	started := now.Add(time.Minute) // reloj del futuro: elapsed negativo

	m := Match{ClockIsRunning: true, ClockStartedAtUTC: &started, ClockAccumulatedMS: 2000}
	StopClock(&m, now)

	require.Equal(t, int64(2000), m.ClockAccumulatedMS)
	assert.False(t, m.ClockIsRunning)
	assert.Nil(t, m.ClockStartedAtUTC)
}

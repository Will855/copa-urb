package fixture

import "time"

// StopClock detiene el cronometro del partido de forma coherente con el
// CHECK chk_clock_consistency (clock_is_running=false implica
// clock_started_at_utc=NULL).
//
// El tiempo ya consumido desde el ultimo arranque se consolida en
// ClockAccumulatedMS, porque el valor acumulado solo crece: nunca se pierde
// tiempo por una parada administrativa.
//
// now lo inyecta el caso de uso (el dominio nunca lee el reloj del sistema).
func StopClock(m *Match, now time.Time) {
	if m.ClockStartedAtUTC != nil {
		elapsed := now.Sub(*m.ClockStartedAtUTC).Milliseconds()
		if elapsed > 0 {
			m.ClockAccumulatedMS += elapsed
		}
		m.ClockStartedAtUTC = nil
	}
	m.ClockIsRunning = false
}

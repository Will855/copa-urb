package match

import "time"

// Start pasa el partido a LIVE y arranca el reloj.
//
// No se puede iniciar un partido finalizado: la unica via para reabrirlo es
// la intervencion administrativa (RevertByAdmin).
func (m *Match) Start(now time.Time) error {
	if m.Status == StatusFinished {
		return ErrMatchFinished
	}
	if m.Status == StatusLive && m.Clock.IsRunning {
		return ErrInvalidTransition("el reloj ya esta en marcha")
	}
	m.Status = StatusLive
	m.Clock.Start(now)
	return nil
}

// Finish cierra el partido y detiene el reloj.
//
// El MVP es obligatorio: el cierre oficial sin MVP deja el acta incompleta.
func (m *Match) Finish(mvpPlayerID string, now time.Time) error {
	if m.Status == StatusFinished {
		return ErrMatchFinished
	}
	if mvpPlayerID == "" {
		return ErrMVPMissing
	}
	m.MVPPlayerID = mvpPlayerID
	m.Clock.Stop(now)
	m.Status = StatusFinished
	return nil
}

// RevertByAdmin devuelve el partido a un estado anterior.
//
// Solo el ADMIN puede revertir la maquina de estados; el Operador 1 (reloj)
// y el Operador 2 (eventos) no. Al volver a LIVE el reloj queda detenido:
// el admin debe arrancar el reloj explicitamente.
func (m *Match) RevertByAdmin(to Status) error {
	switch to {
	case StatusScheduled, StatusLive, StatusFinished:
	default:
		return ErrInvalidTransition("estado de partido invalido")
	}
	if to == StatusLive {
		m.Status = StatusLive
		m.Clock.IsRunning = false
		m.Clock.StartedAtUTC = nil
		return nil
	}
	m.Status = to
	m.Clock.IsRunning = false
	m.Clock.StartedAtUTC = nil
	return nil
}

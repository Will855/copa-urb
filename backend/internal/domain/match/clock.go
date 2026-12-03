package match

import "time"

// Start pone el reloj en marcha.
//
// El instante de arranque es la referencia autoritativa: los clientes derivan
// el tiempo transcurrido localmente corrigiendo el desfase (clock skew).
func (c *ClockState) Start(now time.Time) {
	t := now.UTC()
	c.IsRunning = true
	c.StartedAtUTC = &t
}

// Pause detiene el reloj acumulando el delta_transcurrido.
//
// Es una transicion, no un tick: el delta se calcula una sola vez, en el
// instante de la pausa.
func (c *ClockState) Pause(now time.Time) error {
	if !c.IsRunning {
		return ErrInvalidTransition("el reloj no esta en marcha")
	}
	c.Stop(now)
	return nil
}

// Stop detiene el reloj si esta corriendo. Es idempotente.
//
// Se usa en la regla de reloj cronometrado (STOPPAGE): una falta o un
// timeout detienen el reloj sin exigir un comando de pausa del Operador 1.
func (c *ClockState) Stop(now time.Time) {
	if !c.IsRunning {
		return
	}
	c.AccumulatedMS += c.deltaMS(now)
	c.IsRunning = false
	c.StartedAtUTC = nil
}

// SwitchPeriod cambia de periodo (1 <-> 2).
//
// Ademas de pausar el reloj y reiniciar el acumulado, reinicia a cero las
// faltas acumuladas y los timeouts usados del periodo: es la regla oficial
// de futsal y por eso el reinicio vive en el dominio, no en el caso de uso.
func (c *ClockState) SwitchPeriod(now time.Time) {
	c.Stop(now)
	c.Period = 3 - c.Period
	c.AccumulatedMS = 0
}

// ElapsedMS devuelve el tiempo transcurrido del periodo en el instante now.
func (c *ClockState) ElapsedMS(now time.Time) int64 {
	if c.IsRunning && c.StartedAtUTC != nil {
		return c.AccumulatedMS + c.deltaMS(now)
	}
	return c.AccumulatedMS
}

// deltaMS calcula los milisegundos transcurridos desde el arranque.
func (c *ClockState) deltaMS(now time.Time) int64 {
	if c.StartedAtUTC == nil {
		return 0
	}
	d := now.UTC().Sub(c.StartedAtUTC.UTC())
	if d <= 0 {
		return 0
	}
	return d.Milliseconds()
}

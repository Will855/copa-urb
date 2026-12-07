package clock

import "time"

// Clock abstrae el tiempo para que el dominio sea testeable.
//
// CRITICO: el cronometro autoritativo depende de que TODO el tiempo del
// sistema pase por aqui. Nunca llamar time.Now() directamente en el dominio.
type Clock interface {
	Now() time.Time
	NowUTC() time.Time
}

type realClock struct{}

// New devuelve un Clock basado en el reloj del sistema (UTC).
func New() Clock { return realClock{} }

func (realClock) Now() time.Time { return time.Now() }

// NowUTC devuelve el instante actual en UTC.
func (realClock) NowUTC() time.Time { return time.Now().UTC() }

// Fake es un Clock controlable para tests.
type Fake struct {
	current time.Time
}

// NewFake crea un reloj fake posicionado en t.
func NewFake(t time.Time) *Fake { return &Fake{current: t} }

// Now devuelve el instante actual del reloj fake.
func (f *Fake) Now() time.Time { return f.current }

// NowUTC devuelve el instante actual del reloj fake en UTC.
func (f *Fake) NowUTC() time.Time { return f.current.UTC() }

// Advance mueve el reloj fake forward d.
func (f *Fake) Advance(d time.Duration) { f.current = f.current.Add(d) }

// Set posiciona el reloj fake en t.
func (f *Fake) Set(t time.Time) { f.current = t }

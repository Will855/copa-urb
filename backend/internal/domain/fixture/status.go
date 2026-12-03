package fixture

// Status define la maquina de estados del partido.
//
// Flujo normal: SCHEDULED -> LIVE -> FINISHED.
// El Admin puede revertir (FINISHED -> LIVE, LIVE -> SCHEDULED) mediante el
// override del acta; la mesa tecnica nunca lo hace.
type Status string

const (
	// StatusScheduled es el estado inicial de un partido recien creado.
	StatusScheduled Status = "SCHEDULED"
	// StatusLive indica que el partido esta en curso.
	StatusLive Status = "LIVE"
	// StatusFinished indica que el partido ha terminado.
	StatusFinished Status = "FINISHED"
)

// Valid indica si el estado es conocido por la maquina.
func (s Status) Valid() bool {
	switch s {
	case StatusScheduled, StatusLive, StatusFinished:
		return true
	}
	return false
}

// String implementa fmt.Stringer.
func (s Status) String() string { return string(s) }

// CanTransition indica si la transicion es valida en el flujo normal
// (mesa tecnica). Solo avanza: SCHEDULED -> LIVE -> FINISHED.
func CanTransition(from, to Status) bool {
	switch from {
	case StatusScheduled:
		return to == StatusLive
	case StatusLive:
		return to == StatusFinished
	default:
		return false
	}
}

// CanAdminTransition indica si la transicion es valida para el override
// administrativo. El Admin puede ir a cualquier estado valido, incluidas
// las reversionas, pero nunca a un estado desconocido.
func CanAdminTransition(from, to Status) bool {
	return to.Valid()
}

// IsFinal indica si el partido ya no admite cambios de estado por mesa.
func (s Status) IsFinal() bool { return s == StatusFinished }

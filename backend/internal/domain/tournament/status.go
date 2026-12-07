package tournament

// transiciones define la maquina de estados del torneo.
//
// El torneo solo avanza: de DRAFT se abre, de OPEN arranca, de IN_PROGRESS
// termina. Se permite retroceder a DRAFT (reabrir configuracion) y de
// IN_PROGRESS a OPEN (corregir el calendario) porque ambas son acciones
// legitimas del administrador. FINISHED es terminal.
var transiciones = map[Status][]Status{
	StatusDraft:      {StatusOpen},
	StatusOpen:       {StatusInProgress, StatusDraft},
	StatusInProgress: {StatusFinished, StatusOpen},
	StatusFinished:   {},
}

// CanTransition indica si el estado destino es alcanzable desde el origen.
func CanTransition(from, to Status) bool {
	if !from.Valid() || !to.Valid() {
		return false
	}
	for _, allowed := range transiciones[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// AllowedTransitions lista los estados alcanzables desde el estado dado.
func AllowedTransitions(from Status) []Status {
	allowed := transiciones[from]
	out := make([]Status, len(allowed))
	copy(out, allowed)
	return out
}

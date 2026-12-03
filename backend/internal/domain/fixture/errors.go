package fixture

import "errors"

// Errores de dominio del modulo fixture.
//
// Son sentinelas de `error`: el nucleo no conoce codigos HTTP. El caso de uso
// los traduce a contract.AppError segun el contexto (validacion, conflicto
// o estado invalido).
var (
	// ErrSameTeam: el partido enfrenta a un equipo consigo mismo.
	ErrSameTeam = errors.New("fixture: el equipo local y el visitante son el mismo equipo")

	// ErrTeamNotInTournament: uno de los equipos no pertenece al torneo del partido.
	ErrTeamNotInTournament = errors.New("fixture: el equipo no pertenece al torneo")

	// ErrDuplicatePair: ya existe un partido entre esos dos equipos en la fase.
	ErrDuplicatePair = errors.New("fixture: ya existe un partido entre esos equipos en la fase")

	// ErrInvalidScore: marcador negativo.
	ErrInvalidScore = errors.New("fixture: el marcador no puede ser negativo")

	// ErrInvalidTransition: transicion de estado no permitida por la maquina de estados.
	ErrInvalidTransition = errors.New("fixture: transicion de estado no permitida")

	// ErrNotEnoughTeams: no hay participantes suficientes para generar calendario.
	ErrNotEnoughTeams = errors.New("fixture: se requieren al menos 2 equipos para generar el calendario")

	// ErrInvalidClockState: la combinacion de reloj solicitada es incoherente.
	ErrInvalidClockState = errors.New("fixture: estado de reloj incoherente")

	// ErrInvalidPhase: la fase indicada no existe.
	ErrInvalidPhase = errors.New("fixture: fase de torneo no valida")
)

package mesa

import (
	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Command es un comando de mesa normalizado.
//
// El cliente_mutation_id (UUID v4) se genera en el dispositivo al tocar el
// boton: es la clave de idempotencia del comando.
type Command struct {
	MatchID string
	Kind    match.CommandKind

	ClientMutationID string
	DeviceID         string
	OperatorRole     contract.OperatorRole

	// ClientOccurredAtMS es el instante local del dispositivo (ms epoch).
	ClientOccurredAtMS int64
	// LocalMatchElapsedMS captura el tiempo de juego en el momento del comando:
	// permite reconstruir el minuto oficial aunque la tablet estuviera offline.
	LocalMatchElapsedMS int64

	TeamID      string
	PlayerID    string
	EventID     string
	MVPPlayerID string
}

// CommandResult es el resultado de aplicar un comando.
type CommandResult struct {
	// Match es el estado del partido tras el comando.
	Match *match.Match
	// Event es el evento del acta implicado (si lo hubo).
	Event *match.MatchEvent
	// PersistEvent indica si Event debe insertarse en match_events.
	PersistEvent bool
	// MutationStatus es el estado final de la mutacion.
	MutationStatus MutationStatus
	// StateVersion es la version de estado resultante.
	StateVersion int64
	// Duplicate indica que la mutacion ya se habia procesado.
	Duplicate bool
	// Rejection guarda el error de negocio de una mutacion rechazada.
	Rejection error
	// Publications son los eventos de dominio pendientes de publicar.
	Publications []publication
}

package mesa

// DTOs de la mesa tecnica.
//
// Las peticiones y las respuestas viajan en camelCase, igual que el resto de
// la API. El device_id del operador viaja en el header X-Device-ID.

// ClaimRequest es el cuerpo de POST /mesa/matches/{matchId}/claim.
type ClaimRequest struct {
	// OperatorRole es el rol que reclama el dispositivo: CLOCK o EVENTS.
	OperatorRole string `json:"operatorRole"`
}

// ClockCommandRequest es el cuerpo de POST /mesa/matches/{matchId}/clock.
//
// Command admite START, PAUSE, SWITCH_PERIOD, TIMEOUT y FINISH.
type ClockCommandRequest struct {
	Command string `json:"command"`

	// ClientMutationID es el UUID v4 que el dispositivo genera al tocar el
	// boton: es la clave de idempotencia del comando.
	ClientMutationID string `json:"clientMutationId"`
	// OperatorRole es el rol con el que opera el dispositivo.
	OperatorRole string `json:"operatorRole"`
	// DeviceID es opcional: si falta, se usa el header X-Device-ID.
	DeviceID string `json:"deviceId,omitempty"`

	// ClientOccurredAtMS es el instante local del dispositivo (ms epoch).
	ClientOccurredAtMS int64 `json:"clientOccurredAtMs"`
	// LocalMatchElapsedMS es el tiempo de juego capturado en el dispositivo.
	LocalMatchElapsedMS int64 `json:"localMatchElapsedMs"`

	// TeamID es el equipo que agota el timeout (comando TIMEOUT).
	TeamID string `json:"teamId,omitempty"`
	// MVPPlayerID es el MVP del partido (comando FINISH).
	MVPPlayerID string `json:"mvpPlayerId,omitempty"`
}

// operatorRoleOrDefault normaliza el rol recibido en la peticion.
func operatorRoleOrDefault(value string) string {
	if value == "" {
		return "CLOCK"
	}
	return value
}

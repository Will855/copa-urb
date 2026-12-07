package mesa

// SyncRequest es el cuerpo de POST /mesa/matches/{matchId}/sync.
//
// El dispositivo envia su cola offline completa (o pendiente) y el servidor
// la aplica en orden cronologico local.
type SyncRequest struct {
	Mutations []SyncMutationDTO `json:"mutations"`
}

// SyncMutationDTO es una mutacion de la cola offline.
type SyncMutationDTO struct {
	// ClientMutationID es el UUID v4 generado en el dispositivo.
	ClientMutationID string `json:"clientMutationId"`
	// Command es el tipo de comando (START, PAUSE, GOAL, ...).
	Command string `json:"command"`
	// OperatorRole es el rol con el que se genero la mutacion.
	OperatorRole string `json:"operatorRole"`
	// DeviceID es opcional: si falta, se usa el header X-Device-ID.
	DeviceID string `json:"deviceId,omitempty"`

	// ClientOccurredAtMS ordena el lote (ms epoch).
	ClientOccurredAtMS int64 `json:"clientOccurredAtMs"`
	// LocalMatchElapsedMS es el tiempo de juego local del comando.
	LocalMatchElapsedMS int64 `json:"localMatchElapsedMs"`

	TeamID      string `json:"teamId,omitempty"`
	PlayerID    string `json:"playerId,omitempty"`
	EventID     string `json:"eventId,omitempty"`
	MVPPlayerID string `json:"mvpPlayerId,omitempty"`
}

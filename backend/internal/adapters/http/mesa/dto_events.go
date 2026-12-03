package mesa

// AddEventRequest es el cuerpo de POST /mesa/matches/{matchId}/events.
//
// EventType admite GOAL, FOUL, YELLOW y RED.
type AddEventRequest struct {
	EventType string `json:"eventType"`

	ClientMutationID string `json:"clientMutationId"`
	OperatorRole     string `json:"operatorRole"`
	DeviceID         string `json:"deviceId,omitempty"`

	ClientOccurredAtMS  int64 `json:"clientOccurredAtMs"`
	LocalMatchElapsedMS int64 `json:"localMatchElapsedMs"`

	TeamID   string `json:"teamId"`
	PlayerID string `json:"playerId,omitempty"`
}

// UndoEventRequest es el cuerpo de POST /mesa/matches/{matchId}/events/{eventId}/undo.
//
// El evento a anular viaja en la ruta; aqui solo llega la envoltura de
// idempotencia del comando.
type UndoEventRequest struct {
	ClientMutationID string `json:"clientMutationId"`
	OperatorRole     string `json:"operatorRole"`
	DeviceID         string `json:"deviceId,omitempty"`

	ClientOccurredAtMS int64 `json:"clientOccurredAtMs"`
}

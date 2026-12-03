package events

import (
	"encoding/json"
	"fmt"
)

// Encode serializa un evento al formato JSON que viaja por el WebSocket.
func Encode(ev Event) ([]byte, error) {
	if ev.OccurredAt.IsZero() {
		ev.OccurredAt = nowUTC()
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return nil, fmt.Errorf("events: no se pudo serializar el evento %s: %w", ev.Type, err)
	}
	return b, nil
}

// Decode deserializa un evento recibido por el WebSocket.
func Decode(data []byte) (Event, error) {
	var ev Event
	if err := json.Unmarshal(data, &ev); err != nil {
		return Event{}, fmt.Errorf("events: no se pudo deserializar el evento: %w", err)
	}
	return ev, nil
}

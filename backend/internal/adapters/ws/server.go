package ws

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// Message es el sobre que viaja por el socket.
type Message struct {
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload,omitempty"`
}

// Tipos de mensaje de la sala de mesa tecnica.
const (
	TypeCommandAck   = "COMMAND_ACK"
	TypePresence     = "PRESENCE"
	TypeCommandError = "COMMAND_ERROR"
	TypePing         = "PING"
	TypePong         = "PONG"
)

// ServerOptions configura el comportamiento del servidor WS.
type ServerOptions struct {
	// WriteTimeout es el limite de escritura de un frame.
	WriteTimeout time.Duration
	// MaxMessageBytes limita el tamano de un mensaje entrante.
	MaxMessageBytes int64
}

// DefaultServerOptions son los valores por defecto del servidor WS.
func DefaultServerOptions() ServerOptions {
	return ServerOptions{
		WriteTimeout:    10 * time.Second,
		MaxMessageBytes: 64 * 1024,
	}
}

// ServePublic acepta conexiones de solo lectura para la sala de un torneo.
//
// No requiere autenticacion: es la sala de los visores publicos.
func (h *Hub) ServePublic(w http.ResponseWriter, r *http.Request, tournamentSlug string) {
	h.serve(w, r, RoomKey{Kind: RoomTournament, ID: tournamentSlug}, nil)
}

// ServeMatch acepta conexiones para la sala de mesa tecnica de un partido.
//
// Requiere un principal autenticado con rol REFEREE o ADMIN.
func (h *Hub) ServeMatch(w http.ResponseWriter, r *http.Request, matchID string, principal contract.Principal) {
	h.serve(w, r, RoomKey{Kind: RoomMatch, ID: matchID}, &principal)
}

// serve es la implementacion comun de ambas salas.
func (h *Hub) serve(w http.ResponseWriter, r *http.Request, room RoomKey, principal *contract.Principal) {
	opts := DefaultServerOptions()

	// El PWA corre en un origen distinto al de la API, asi que el handshake
	// debe aceptar explicitamente los origenes configurados. Con
	// OriginPatterns vacio, coder/websocket rechaza cualquier Origin que no
	// coincida con el host de la peticion.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: len(h.originPatterns) == 0,
		OriginPatterns:     h.originPatterns,
	})
	if err != nil {
		logger.FromContext(r.Context()).Warn("ws_accept_failed", "room", room.ID, "error", err)
		return
	}

	conn.SetReadLimit(opts.MaxMessageBytes)

	client := &Client{
		ID:   newClientID(),
		Room: room,
		send: make(chan []byte, 64),
	}

	h.Join(room, client)
	defer func() {
		h.Leave(room, client.ID)
		client.Close()
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go h.writePump(ctx, conn, client)
	h.readPump(ctx, conn, client, principal)
}

// readPump lee mensajes entrantes del socket.
//
// En la sala publica los mensajes del cliente se ignoran (es solo lectura).
// En la sala de mesa se ignoran tambien: los comandos viajan por HTTP POST
// y el socket solo difunde el estado autoritativo. Esto evita dos caminos
// de escritura para el mismo comando, que es la causa clasica de carreras.
func (h *Hub) readPump(ctx context.Context, conn *websocket.Conn, client *Client, principal *contract.Principal) {
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case TypePing:
			_ = conn.Write(ctx, websocket.MessageText, mustJSON(Message{Type: TypePong}))
		case TypeCommandAck, TypeCommandError:
			// Acuses del cliente: se ignoran en el servidor.
		}
	}
}

// writePump escribe los mensajes encolados hacia el socket.
//
// Detecta clientes lentos: si el buffer se llena y el write se bloquea,
// se desconecta al cliente para no arrastrar al hub.
func (h *Hub) writePump(ctx context.Context, conn *websocket.Conn, client *Client) {
	ticker := time.NewTicker(HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-client.Outgoing():
			if !ok {
				_ = conn.Close(websocket.StatusNormalClosure, "")
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}

		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

// BroadcastEvent serializa y difunde un evento de dominio en una sala.
func (h *Hub) BroadcastEvent(room RoomKey, ev events.Event) {
	msg, err := events.Encode(ev)
	if err != nil {
		return
	}
	h.Broadcast(room, msg)
}

// mustJSON serializa un mensaje; ante error devuelve un mensaje minimo.
func mustJSON(m Message) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		return []byte(`{"type":"ERROR"}`)
	}
	return b
}

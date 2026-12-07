// Package ws implementa el Hub de WebSockets en memoria.
//
// Hay dos tipos de sala:
//   - Sala de torneo  (/ws/tournaments/:slug/public): solo lectura, para visores.
//   - Sala de mesa    (/ws/matches/:matchId/mesa): requiere JWT REFEREE/ADMIN.
package ws

import (
	"sync"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// RoomKind distingue el tipo de sala.
type RoomKind string

const (
	RoomTournament RoomKind = "tournament"
	RoomMatch      RoomKind = "match"
)

// RoomKey identifica univocamente una sala.
type RoomKey struct {
	Kind RoomKind
	ID   string // slug del torneo o id del partido
}

// Client es una conexion WebSocket activa dentro de una sala.
type Client struct {
	ID     string
	Room   RoomKey
	send   chan []byte
	closed bool
	mu     sync.Mutex
}

// Send encola un mensaje para el cliente. No bloquea: si el buffer esta
// lleno, el cliente se considera lento y se desconecta.
func (c *Client) Send(msg []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	select {
	case c.send <- msg:
	default:
		c.closed = true
		close(c.send)
	}
}

// Outgoing es el canal de salida del cliente, consumido por el writer.
func (c *Client) Outgoing() <-chan []byte { return c.send }

// Close marca el cliente como cerrado.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.send)
	}
}

// Closed indica si el cliente ya fue cerrado.
func (c *Client) Closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Hub mantiene las salas y sus clientes.
type Hub struct {
	mu    sync.RWMutex
	rooms map[RoomKey]map[string]*Client

	// originPatterns son los origenes permitidos en el handshake.
	//
	// Vacio significa "aceptar cualquier Origin", que es correcto en
	// desarrollo pero NO en produccion: alli se debe construir el hub con
	// los origenes del PWA via NewHubWithOrigins.
	originPatterns []string
}

// NewHub crea un hub vacio que acepta cualquier Origin.
//
// Usar solo en desarrollo y tests.
func NewHub() *Hub {
	return NewHubWithOrigins(nil)
}

// NewHubWithOrigins crea un hub que solo acepta los origenes dados.
//
// El PWA corre en un origen distinto al de la API, asi que el handshake
// necesita esta lista explicita.
func NewHubWithOrigins(originPatterns []string) *Hub {
	return &Hub{
		rooms:          map[RoomKey]map[string]*Client{},
		originPatterns: originPatterns,
	}
}

// Join agrega un cliente a una sala.
func (h *Hub) Join(room RoomKey, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[room] == nil {
		h.rooms[room] = map[string]*Client{}
	}
	h.rooms[room][c.ID] = c
}

// Leave quita un cliente de una sala y elimina la sala si queda vacia.
func (h *Hub) Leave(room RoomKey, clientID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, ok := h.rooms[room]
	if !ok {
		return
	}
	delete(clients, clientID)
	if len(clients) == 0 {
		delete(h.rooms, room)
	}
}

// Broadcast envia un mensaje a todos los clientes de una sala.
func (h *Hub) Broadcast(room RoomKey, msg []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.rooms[room]))
	for _, c := range h.rooms[room] {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		c.Send(msg)
	}
}

// BroadcastTournament envia un mensaje a la sala publica de un torneo.
func (h *Hub) BroadcastTournament(tournamentSlug string, msg []byte) {
	h.Broadcast(RoomKey{Kind: RoomTournament, ID: tournamentSlug}, msg)
}

// BroadcastMatch envia un mensaje a la sala de mesa de un partido.
func (h *Hub) BroadcastMatch(matchID string, msg []byte) {
	h.Broadcast(RoomKey{Kind: RoomMatch, ID: matchID}, msg)
}

// RoomSize devuelve cuantos clientes hay en una sala.
func (h *Hub) RoomSize(room RoomKey) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[room])
}

// Presence de la sala de mesa: indica que operadores estan conectados.
type Presence struct {
	ClockConnected  bool
	EventsConnected bool
	Clients         int
}

// Presence devuelve el estado de presencia de la mesa de un partido.
func (h *Hub) Presence(matchID string) Presence {
	h.mu.RLock()
	defer h.mu.RUnlock()

	p := Presence{}
	p.Clients = len(h.rooms[RoomKey{Kind: RoomMatch, ID: matchID}])
	return p
}

// Publish implementa ports.EventPublisher: enruta un evento de dominio a
// las salas correspondientes segun su topico.
func (h *Hub) Publish(ev events.Event) {
	msg, err := events.Encode(ev)
	if err != nil {
		return
	}

	switch ev.Topic {
	case events.TopicMatch:
		h.BroadcastMatch(ev.MatchID, msg)
		if ev.TournamentID != "" {
			h.BroadcastTournament(ev.TournamentID, msg)
		}
	case events.TopicStandings:
		if ev.TournamentID != "" {
			h.BroadcastTournament(ev.TournamentID, msg)
		}
	case events.TopicNews, events.TopicTournament:
		h.BroadcastTournament(ev.TournamentID, msg)
	}
}

// HeartbeatInterval es el periodo del ping/pong de keepalive.
const HeartbeatInterval = 25 * time.Second

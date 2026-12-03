// Package events define el catalogo de eventos de dominio que se publican
// en el bus interno y se reenvian por WebSocket.
//
// Regla: los modulos de dominio NO se importan entre si. Se comunican
// publicando eventos tipados. Esto mantiene el acoplamiento en un solo
// punto y permite invalidar caches de forma uniforme.
package events

import "time"

// Topic identifica el canal de publicacion.
type Topic string

const (
	TopicTournament Topic = "tournament"
	TopicMatch      Topic = "match"
	TopicStandings  Topic = "standings"
	TopicNews       Topic = "news"
)

// Type es el nombre del evento, tal como viaja por el WS.
type Type string

const (
	TypeMatchScoreUpdated    Type = "MATCH_SCORE_UPDATED"
	TypeMatchClockSync       Type = "MATCH_CLOCK_SYNC"
	TypeMatchEventAdded      Type = "MATCH_EVENT_ADDED"
	TypeMatchEventVoided     Type = "MATCH_EVENT_VOIDED"
	TypeMatchFinished        Type = "MATCH_FINISHED"
	TypeMatchStarted         Type = "MATCH_STARTED"
	TypeStandingsInvalidated Type = "STANDINGS_INVALIDATED"
	TypeNewsPublished        Type = "NEWS_PUBLISHED"
	TypeTournamentUpdated    Type = "TOURNAMENT_UPDATED"
)

// Event es el sobre que viaja por el bus y por el WS.
type Event struct {
	Type         Type           `json:"type"`
	Topic        Topic          `json:"topic"`
	TournamentID string         `json:"tournament_id,omitempty"`
	MatchID      string         `json:"match_id,omitempty"`
	Payload      map[string]any `json:"payload,omitempty"`
	StateVersion int64          `json:"state_version,omitempty"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

// Publisher publica eventos al bus. Lo implementa el hub WS (con respaldo
// Redis PubSub para multi-instancia).
type Publisher interface {
	Publish(ev Event)
}

// Bus local en memoria: implementacion por defecto para una sola instancia.
type Bus struct {
	subs map[Topic][]func(Event)
}

// NewBus crea un bus de eventos en memoria.
func NewBus() *Bus {
	return &Bus{subs: map[Topic][]func(Event){}}
}

// Subscribe registra un handler para un topic y devuelve la funcion para
// cancelar la suscripcion.
func (b *Bus) Subscribe(topic Topic, h func(Event)) func() {
	b.subs[topic] = append(b.subs[topic], h)
	return func() {
		list := b.subs[topic]
		for i, fn := range list {
			if fn != nil {
				b.subs[topic] = append(list[:i], list[i+1:]...)
				return
			}
		}
	}
}

// Publish entrega el evento a los subscribers del topic.
func (b *Bus) Publish(ev Event) {
	for _, h := range b.subs[ev.Topic] {
		h(ev)
	}
}

package bridge

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/adapters/ws"
	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// PublicRoomBroadcaster reenvia a la sala publica los eventos de dominio.
//
// El hub enruta los eventos de torneo por `tournament_id`, pero la sala
// publica se identifica por el SLUG (`/ws/tournaments/:slug/public`). Sin
// este puente los visores publicos nunca recibirian nada: este adaptador
// resuelve el slug y difunde el mismo sobre ya codificado.
type PublicRoomBroadcaster struct {
	tournaments *tournament.Service
	hub         *ws.Hub
}

// NewPublicRoomBroadcaster crea el puente.
func NewPublicRoomBroadcaster(tournaments *tournament.Service, hub *ws.Hub) *PublicRoomBroadcaster {
	return &PublicRoomBroadcaster{tournaments: tournaments, hub: hub}
}

// Publish resuelve el slug del torneo y difunde el evento en su sala publica.
//
// Nunca falla: un evento que no se puede enrutar se descarta con un warning,
// porque la difusion en tiempo real no puede tumbar al comando que la origino.
func (b *PublicRoomBroadcaster) Publish(ev events.Event) {
	if ev.TournamentID == "" {
		return
	}

	log := logger.FromContext(context.Background())

	t, err := b.tournaments.GetByID(context.Background(), ev.TournamentID)
	if err != nil || t == nil {
		log.Warn("ws_public_room_skipped", "tournament_id", ev.TournamentID, "error", err)
		return
	}

	msg, err := events.Encode(ev)
	if err != nil {
		log.Warn("ws_public_room_encode_failed", "tournament_id", ev.TournamentID, "error", err)
		return
	}

	b.hub.BroadcastTournament(t.Slug, msg)
}

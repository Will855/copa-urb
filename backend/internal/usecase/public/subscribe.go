package public

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// SubscribeCacheInvalidation registra la invalidacion del agregado de
// portada ante eventos de dominio.
//
// Se suscribe al topic de noticias (una noticia publicada o despublicada
// cambia la seccion NOTICIAS) y al de torneos (una noticia de torneo puede
// alterar el estado de la tarjeta del torneo). Devuelve la funcion que
// cancela la suscripcion.
//
// Uso en la integracion:
//
//	publicSvc.SubscribeCacheInvalidation(bus)
func (s *Service) SubscribeCacheInvalidation(bus *events.Bus) func() {
	if bus == nil {
		return func() {}
	}

	invalidate := func(events.Event) {
		s.InvalidateCache(context.Background())
	}

	cancelNews := bus.Subscribe(events.TopicNews, invalidate)
	cancelTournament := bus.Subscribe(events.TopicTournament, invalidate)

	return func() {
		cancelNews()
		cancelTournament()
	}
}

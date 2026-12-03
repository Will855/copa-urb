package news

import (
	"context"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

// Publish publica la noticia: fija published_at_utc y la hace visible.
//
// La fecha se toma del reloj inyectado, nunca de time.Now, para que el
// comportamiento sea determinista en tests.
func (s *Service) Publish(ctx context.Context, id string) (domainnews.NewsPost, error) {
	post, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}
	return s.publish(ctx, post)
}

// Unpublish retira la noticia de la portada.
//
// published_at_utc vuelve a NULL, cumpliendo la invariante del CHECK
// chk_news_published_at.
func (s *Service) Unpublish(ctx context.Context, id string) (domainnews.NewsPost, error) {
	post, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}

	post.Unpublish()

	updated, err := s.repo.Update(ctx, post)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}

	s.publishNewsEvent(updated, false)
	return updated, nil
}

// publish aplica la transicion de publicacion y persiste.
//
// Si la noticia ya estaba publicada se conserva la fecha original: re-publicar
// no debe reordenar la portada de golpe.
func (s *Service) publish(ctx context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	if post.IsPublished && post.PublishedAtUTC != nil {
		publishedAt := *post.PublishedAtUTC
		if err := post.Publish(publishedAt); err != nil {
			return domainnews.NewsPost{}, err
		}
	} else {
		if err := post.Publish(s.clock.NowUTC()); err != nil {
			return domainnews.NewsPost{}, err
		}
	}

	updated, err := s.repo.Update(ctx, post)
	if err != nil {
		return domainnews.NewsPost{}, notFoundOrNil(err)
	}

	s.publishNewsEvent(updated, true)
	return updated, nil
}

// setPublicationState aplica la transicion de publicacion en memoria.
//
// Devuelve true si el estado cambio. Se usa en la edicion parcial, donde
// publicar y despublicar son parte del mismo guardado.
func (s *Service) setPublicationState(post *domainnews.NewsPost, published bool) (bool, error) {
	if post.IsPublished == published {
		return false, nil
	}
	if !published {
		post.Unpublish()
		return true, nil
	}
	if err := post.Publish(s.clock.NowUTC()); err != nil {
		return false, err
	}
	return true, nil
}

// publishNewsEvent emite los eventos de dominio correspondientes.
//
// NEWS_PUBLISHED alimenta la seccion de noticias del Portal Home.
// TOURNAMENT_UPDATED se emite cuando la noticia pertenece a un torneo,
// para que los caches de ese torneo se invaliden.
func (s *Service) publishNewsEvent(post domainnews.NewsPost, published bool) {
	if s.publisher == nil {
		return
	}

	now := s.clock.NowUTC()
	tournamentID := post.TournamentIDValue()

	payload := map[string]any{
		"news_id":  post.ID,
		"slug":     post.Slug,
		"category": post.Category.String(),
		"title":    post.Title,
		"pinned":   post.IsPinned,
	}

	if published {
		payload["published_at_utc"] = post.PublishedAtUTC
		s.publisher.Publish(events.Event{
			Type:         events.TypeNewsPublished,
			Topic:        events.TopicNews,
			TournamentID: tournamentID,
			Payload:      payload,
			OccurredAt:   now,
		})
	}

	if tournamentID != "" {
		s.publisher.Publish(events.Event{
			Type:         events.TypeTournamentUpdated,
			Topic:        events.TopicTournament,
			TournamentID: tournamentID,
			Payload:      map[string]any{"reason": "news_updated"},
			OccurredAt:   now,
		})
	}
}

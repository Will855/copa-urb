// Package news orquesta los casos de uso de comunicados oficiales.
//
// El puerto de persistencia lo define este propio paquete (patron
// "consumer owns the interface"): el adaptador postgres lo implementa sin
// que el nucleo dependa de la infraestructura.
package news

import (
	"context"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
)

// Repository es el puerto de persistencia de noticias.
//
// Implementado por internal/adapters/postgres/news.
type Repository interface {
	// Create inserta una noticia y devuelve la entidad persistida.
	Create(ctx context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error)
	// Update guarda los campos editables de una noticia.
	Update(ctx context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error)
	// GetByID devuelve la noticia con ese id.
	GetByID(ctx context.Context, id string) (domainnews.NewsPost, error)
	// GetBySlug devuelve la noticia con ese slug.
	GetBySlug(ctx context.Context, slug string) (domainnews.NewsPost, error)
	// Delete elimina la noticia; devuelve NotFound si no existia.
	Delete(ctx context.Context, id string) error
	// ListPublished devuelve las noticias publicadas que cumplen el filtro,
	// ordenadas por is_pinned DESC, published_at_utc DESC, junto al total
	// de coincidencias para la paginacion.
	ListPublished(ctx context.Context, f ListFilter) ([]domainnews.NewsPost, int, error)
	// TournamentIDBySlug resuelve el id de un torneo por su slug.
	TournamentIDBySlug(ctx context.Context, slug string) (string, error)
}

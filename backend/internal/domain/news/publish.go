package news

import (
	"time"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Publish marca la noticia como publicada y fija published_at_utc.
//
// El instante se recibe por parametro (nunca time.Now) para que el dominio
// sea determinista y testeable. Reemplazar la fecha mantiene la coherencia
// con el CHECK chk_news_published_at, que exige published_at_utc NOT NULL
// cuando is_published es verdadero.
func (p *NewsPost) Publish(at time.Time) *contract.AppError {
	if at.IsZero() {
		return contract.Validation("la fecha de publicacion es obligatoria", nil)
	}
	if p.Slug == "" {
		return contract.Validation("no se puede publicar una noticia sin slug", nil)
	}
	utc := at.UTC()
	p.IsPublished = true
	p.PublishedAtUTC = &utc
	return nil
}

// Unpublish retira la noticia de la portada.
//
// published_at_utc vuelve a NULL: la noticia deja de tener fecha de
// publicacion valida y el CHECK sigue cumpliendose.
func (p *NewsPost) Unpublish() {
	p.IsPublished = false
	p.PublishedAtUTC = nil
}

// CheckPublishInvariant verifica la invariante que impone el CHECK de la
// base de datos: si is_published es verdadero, published_at_utc no puede
// ser NULL.
func (p NewsPost) CheckPublishInvariant() *contract.AppError {
	if p.IsPublished && p.PublishedAtUTC == nil {
		return contract.InvalidState("una noticia publicada debe tener published_at_utc")
	}
	if !p.IsPublished && p.PublishedAtUTC != nil {
		return contract.InvalidState("una noticia no publicada no debe tener published_at_utc")
	}
	return nil
}

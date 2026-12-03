package tournament

import (
	"context"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// GetByID devuelve el torneo por su identificador.
//
// Si no existe devuelve un NOT_FOUND de dominio.
func (s *Service) GetByID(ctx context.Context, id string) (*domain.Tournament, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, domain.ErrorTorneoNoEncontrado(id)
	}
	return t, nil
}

// GetBySlug devuelve el torneo por su slug publico.
//
// Si no existe devuelve un NOT_FOUND de dominio.
func (s *Service) GetBySlug(ctx context.Context, slug string) (*domain.Tournament, error) {
	t, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, domain.ErrorTorneoNoEncontrado(slug)
	}
	return t, nil
}

// List devuelve los torneos que encajan en el filtro.
func (s *Service) List(ctx context.Context, f ListFilter) ([]domain.Tournament, error) {
	return s.repo.List(ctx, f)
}

// ListActive devuelve los torneos vigentes para el agregado de portada.
//
// Limita el numero de resultados para no arrastrar toda la tabla; limit <= 0
// usa un valor por defecto prudente.
func (s *Service) ListActive(ctx context.Context, limit int) ([]domain.Tournament, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.ListActive(ctx, limit)
}

// Package tournament orquesta los casos de uso de la configuracion maestra
// del torneo.
//
// El nucleo no importa adaptadores: depende de las interfaces de este
// paquete (Repository, RosterCounter) y de los puertos compartidos.
package tournament

import (
	"context"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
)

// ListFilter acota los torneos devueltos por List.
type ListFilter struct {
	// Status filtra por estado; nil significa "cualquiera".
	Status *domain.Status
	// Query filtra por nombre o slug (coincidencia parcial, insensible a mayusculas).
	Query string
	// Limit acota el numero de resultados (0 = sin limite explicito, usa el default).
	Limit int
	// Offset permite paginar.
	Offset int
}

// Repository persiste los torneos.
//
// La implementacion real vive en internal/adapters/postgres/tournament.
type Repository interface {
	// Create inserta un torneo nuevo y devuelve la entidad persistida (con ID y timestamps).
	Create(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error)
	// GetByID devuelve el torneo por su identificador.
	GetByID(ctx context.Context, id string) (*domain.Tournament, error)
	// GetBySlug devuelve el torneo por su slug publico.
	GetBySlug(ctx context.Context, slug string) (*domain.Tournament, error)
	// Update guarda la configuracion completa del torneo.
	Update(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error)
	// List devuelve los torneos que encajan en el filtro.
	List(ctx context.Context, f ListFilter) ([]domain.Tournament, error)
	// ListActive devuelve los torneos vigentes (OPEN/IN_PROGRESS), ordenados
	// por fecha de cierre de inscripcion. La usa el agregado de portada.
	ListActive(ctx context.Context, limit int) ([]domain.Tournament, error)
	// SlugExists indica si ya hay un torneo con ese slug.
	SlugExists(ctx context.Context, slug string) (bool, error)
}

// RosterCounter es la capacidad minima que este modulo necesita del modulo
// de roster.
//
// Se declara aqui (patron "consumer owns the interface") para no depender de
// otro dominio: otro agente implementara este metodo sobre la tabla players.
type RosterCounter interface {
	// CountPlayersInTeam devuelve cuantos jugadores hay inscritos actualmente
	// en las plantillas del torneo. Se usa para impedir bajar max_players por
	// debajo de la plantilla real.
	CountPlayersInTeam(ctx context.Context, tournamentID string) (int, error)
}

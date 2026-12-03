// Package roster contiene los casos de uso del administrador de invitaciones:
// generar tokens, listarlos y revocarlos.
//
// El repositorio se define aqui ("consumer owns the interface"): este paquete
// no importa adapters, solo define el puerto que el adaptador de Postgres
// implementara.
package roster

import (
	"context"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// Repository es el puerto de persistencia de invitaciones.
type Repository interface {
	// Create inserta una invitacion. Si el token ya existe devuelve
	// domain.ErrTokenCollision para que el caso de uso reintente.
	Create(ctx context.Context, inv domain.Invitation) (domain.Invitation, error)
	// GetByID devuelve la invitacion por su identificador.
	GetByID(ctx context.Context, id string) (domain.Invitation, error)
	// GetByToken devuelve la invitacion por su token.
	GetByToken(ctx context.Context, token string) (domain.Invitation, error)
	// ListByTournament devuelve todas las invitaciones de un torneo.
	ListByTournament(ctx context.Context, tournamentID string) ([]domain.Invitation, error)
	// CountActive cuenta las invitaciones AVAILABLE de un torneo.
	CountActive(ctx context.Context, tournamentID string) (int, error)
	// Revoke marca la invitacion como REVOKED.
	Revoke(ctx context.Context, id string) error
}

// TournamentCapacityProvider entrega el limite de equipos de un torneo.
//
// Lo implementara el modulo `tournament` (no se implementa aqui): este
// paquete define la interfaz minima que necesita.
type TournamentCapacityProvider interface {
	// MaxTeams devuelve tournament.max_teams.
	MaxTeams(ctx context.Context, tournamentID string) (int, error)
}

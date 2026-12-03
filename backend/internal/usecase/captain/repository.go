// Package captain implementa el flujo del capitan: canje de invitacion,
// login, gestion de la plantilla y transferencia de capitania.
package captain

import (
	"context"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// Repository es el puerto de persistencia de equipos y jugadores.
//
// Los metodos marcados como parte del canje atomico deben ejecutarse dentro
// de la misma transaccion: el adaptador resuelve la querier activa del
// contexto, de modo que el SELECT ... FOR UPDATE y los INSERT posteriores
// comparten la misma transaccion.
type Repository interface {
	// LockInvitationByToken lee la invitacion con SELECT ... FOR UPDATE.
	LockInvitationByToken(ctx context.Context, token string) (domain.Invitation, error)
	// MarkInvitationRedeemed marca la invitacion como REDEEMED.
	MarkInvitationRedeemed(ctx context.Context, id string, at time.Time) error
	// CountTeams cuenta los equipos del torneo (cupo de max_teams).
	CountTeams(ctx context.Context, tournamentID string) (int, error)
	// InsertTeam inserta el equipo creado por el canje.
	InsertTeam(ctx context.Context, team domain.Team) (domain.Team, error)
	// InsertPlayer inserta un jugador de la plantilla.
	InsertPlayer(ctx context.Context, player domain.Player) (domain.Player, error)

	// FindTeamByAccessCode busca un equipo por su codigo de acceso.
	FindTeamByAccessCode(ctx context.Context, accessCode string) (domain.Team, error)
	// FindTeamByID busca un equipo por su identificador.
	FindTeamByID(ctx context.Context, id string) (domain.Team, error)
	// FindTeamByInvitationToken busca el equipo creado por una invitacion.
	FindTeamByInvitationToken(ctx context.Context, token string) (domain.Team, error)

	// ListPlayers devuelve la plantilla del equipo ordenada por dorsal.
	ListPlayers(ctx context.Context, teamID string) ([]domain.Player, error)
	// CountPlayers cuenta los jugadores del equipo.
	CountPlayers(ctx context.Context, teamID string) (int, error)
	// FindPlayerByID busca un jugador por su identificador.
	FindPlayerByID(ctx context.Context, id string) (domain.Player, error)
	// UpdatePlayer actualiza los datos editables de un jugador.
	UpdatePlayer(ctx context.Context, player domain.Player) error
	// DeletePlayer elimina un jugador de la plantilla.
	DeletePlayer(ctx context.Context, id string) error
	// ClearCaptain desmarca al capitan actual del equipo.
	ClearCaptain(ctx context.Context, teamID string) error
}

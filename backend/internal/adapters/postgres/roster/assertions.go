package roster

import (
	usecaseRoster "github.com/copaurb/futsalpro/backend/internal/usecase/roster"
)

// Verificaciones en tiempo de compilacion: los repositorios de Postgres
// deben satisfacer los puertos definidos por los casos de uso.
var (
	_ usecaseRoster.Repository                 = (*InvitationRepo)(nil)
	_ usecaseRoster.TournamentCapacityProvider = (*TournamentCapacity)(nil)
)

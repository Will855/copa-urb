package roster

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// CaptainRepo une los repositorios de equipos y jugadores para satisfacer el
// puerto captain.Repository con una sola dependencia.
type CaptainRepo struct {
	*TeamRepo
	*PlayerRepo
}

// NewCaptainRepo crea el repositorio del flujo de capitan.
func NewCaptainRepo(txm *postgres.TxManager) *CaptainRepo {
	return &CaptainRepo{TeamRepo: NewTeamRepo(txm), PlayerRepo: NewPlayerRepo(txm)}
}

// TournamentCapacity lee tournament.max_teams directamente de la BD.
//
// Implementa roster.TournamentCapacityProvider para el caso de uso
// administrativo de invitaciones. El modulo `tournament` puede aportar un
// proveedor propio; este queda disponible como alternativa directa.
type TournamentCapacity struct {
	txm *postgres.TxManager
}

// NewTournamentCapacity crea el proveedor de capacidad de torneo.
func NewTournamentCapacity(txm *postgres.TxManager) *TournamentCapacity {
	return &TournamentCapacity{txm: txm}
}

// MaxTeams devuelve tournament.max_teams.
func (p *TournamentCapacity) MaxTeams(ctx context.Context, tournamentID string) (int, error) {
	q := p.txm.Resolve(ctx)

	const query = `SELECT max_teams FROM tournaments WHERE id = $1`

	var maxTeams int
	if err := q.QueryRow(ctx, query, tournamentID).Scan(&maxTeams); err != nil {
		if isNoRows(err) {
			return 0, domainNotFound()
		}
		return 0, wrapDB("select max_teams", err)
	}
	return maxTeams, nil
}

// TournamentRules lee las reglas de plantilla del torneo.
//
// Implementa captain.TournamentRulesProvider leyendo siempre de la
// configuracion del torneo: ninguna regla se quema en codigo.
type TournamentRules struct {
	txm *postgres.TxManager
}

// NewTournamentRules crea el proveedor de reglas de torneo.
func NewTournamentRules(txm *postgres.TxManager) *TournamentRules {
	return &TournamentRules{txm: txm}
}

// GetRules devuelve max_teams, max_players, min_players y el plazo de
// inscripcion del torneo.
func (p *TournamentRules) GetRules(ctx context.Context, tournamentID string) (captain.Rules, error) {
	q := p.txm.Resolve(ctx)

	const query = `
		SELECT max_teams, max_players, min_players, registration_deadline_utc
		FROM tournaments WHERE id = $1`

	var (
		rules    captain.Rules
		deadline time.Time
	)
	err := q.QueryRow(ctx, query, tournamentID).Scan(&rules.MaxTeams, &rules.MaxPlayers, &rules.MinPlayers, &deadline)
	if err != nil {
		if isNoRows(err) {
			return captain.Rules{}, domainNotFound()
		}
		return captain.Rules{}, wrapDB("select tournament rules", err)
	}
	rules.RegistrationDeadlineUTC = deadline.UTC()
	return rules, nil
}

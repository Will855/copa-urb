package auth

import (
	"context"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
)

// FindTeamByAccessCode busca el equipo por su codigo de acceso.
//
// El codigo es unico por torneo (UNIQUE (tournament_id, access_code)); se
// exige ademas que el PIN este presente para que el capitan pueda
// autenticarse.
func (r *Repository) FindTeamByAccessCode(ctx context.Context, accessCode string) (domainauth.CaptainCredential, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, name, access_code, captain_pin_hash
		FROM teams
		WHERE access_code = $1`

	return scanCaptainCredential(q.QueryRow(ctx, query, accessCode))
}

// FindTeamByInvitationToken busca el equipo creado por una invitacion
// canjeada.
func (r *Repository) FindTeamByInvitationToken(ctx context.Context, token string) (domainauth.CaptainCredential, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT t.id, t.tournament_id, t.name, t.access_code, t.captain_pin_hash
		FROM teams t
		WHERE t.invitation_id = (SELECT id FROM invitations WHERE token = $1)`

	return scanCaptainCredential(q.QueryRow(ctx, query, token))
}

// scanCaptainCredential mapea una fila de teams a las credenciales del
// capitan.
func scanCaptainCredential(row interface{ Scan(dest ...any) error }) (domainauth.CaptainCredential, error) {
	var c domainauth.CaptainCredential
	err := row.Scan(&c.TeamID, &c.TournamentID, &c.TeamName, &c.AccessCode, &c.CaptainPINHash)
	if err != nil {
		return domainauth.CaptainCredential{}, translateError(err, "equipo no encontrado")
	}
	return c, nil
}

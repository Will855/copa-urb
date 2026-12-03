package roster

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// TeamRepo implementa el puerto de equipos y el canje atomico del modulo
// captain.
//
// Todas las operaciones usan txManager.Resolve(ctx): dentro de un WithinTx
// se ejecutan sobre la transaccion activa, lo que permite el canje atomico
// (docs/04 §6.1).
type TeamRepo struct {
	txm *postgres.TxManager
}

// NewTeamRepo crea el repositorio de equipos.
func NewTeamRepo(txm *postgres.TxManager) *TeamRepo {
	return &TeamRepo{txm: txm}
}

// LockInvitationByToken lee la invitacion con SELECT ... FOR UPDATE.
//
// El bloqueo pesimista serializa dos canjes concurrentes del mismo token.
func (r *TeamRepo) LockInvitationByToken(ctx context.Context, token string) (domain.Invitation, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, token, urbanization, status, redeemed_at_utc, created_at_utc
		FROM invitations WHERE token = $1 FOR UPDATE`

	return scanInvitation(q.QueryRow(ctx, query, token))
}

// MarkInvitationRedeemed marca la invitacion como canjeada.
func (r *TeamRepo) MarkInvitationRedeemed(ctx context.Context, id string, at time.Time) error {
	q := r.txm.Resolve(ctx)

	const query = `
		UPDATE invitations SET status = 'REDEEMED', redeemed_at_utc = $2
		WHERE id = $1 AND status = 'AVAILABLE'`

	tag, err := q.Exec(ctx, query, id, at)
	if err != nil {
		return wrapDB("mark invitation redeemed", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTokenRedeemed()
	}
	return nil
}

// CountTeams cuenta los equipos de un torneo.
func (r *TeamRepo) CountTeams(ctx context.Context, tournamentID string) (int, error) {
	q := r.txm.Resolve(ctx)

	const query = `SELECT COUNT(*) FROM teams WHERE tournament_id = $1`

	var count int
	if err := q.QueryRow(ctx, query, tournamentID).Scan(&count); err != nil {
		return 0, wrapDB("count teams", err)
	}
	return count, nil
}

// InsertTeam inserta el equipo creado en el canje.
func (r *TeamRepo) InsertTeam(ctx context.Context, team domain.Team) (domain.Team, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		INSERT INTO teams (
			id, tournament_id, invitation_id, name, urbanization,
			color_hex, captain_name, access_code, captain_pin_hash,
			created_at_utc, updated_at_utc)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, tournament_id, invitation_id, name, urbanization,
		          color_hex, captain_name, access_code, captain_pin_hash,
		          created_at_utc, updated_at_utc`

	var out domain.Team
	err := q.QueryRow(ctx, query,
		team.ID, team.TournamentID, nullableInvitationID(team.InvitationID), team.Name, team.Urbanization,
		team.ColorHex, team.CaptainName, team.AccessCode, team.CaptainPINHash,
		team.CreatedAtUTC, team.UpdatedAtUTC,
	).Scan(&out.ID, &out.TournamentID, &out.InvitationID, &out.Name, &out.Urbanization,
		&out.ColorHex, &out.CaptainName, &out.AccessCode, &out.CaptainPINHash,
		&out.CreatedAtUTC, &out.UpdatedAtUTC)
	if err != nil {
		if translated := translateTeamInsertError(err, team.Name); translated != err {
			return domain.Team{}, translated
		}
		return domain.Team{}, wrapDB("insert team", err)
	}
	return out, nil
}

// FindTeamByAccessCode busca el equipo por su codigo de acceso.
func (r *TeamRepo) FindTeamByAccessCode(ctx context.Context, accessCode string) (domain.Team, error) {
	q := r.txm.Resolve(ctx)

	const query = teamSelect + ` WHERE access_code = $1`

	return scanTeam(q.QueryRow(ctx, query, accessCode))
}

// FindTeamByID busca el equipo por su identificador.
func (r *TeamRepo) FindTeamByID(ctx context.Context, id string) (domain.Team, error) {
	q := r.txm.Resolve(ctx)

	const query = teamSelect + ` WHERE id = $1`

	return scanTeam(q.QueryRow(ctx, query, id))
}

// FindTeamByInvitationToken busca el equipo creado por una invitacion canjeada.
func (r *TeamRepo) FindTeamByInvitationToken(ctx context.Context, token string) (domain.Team, error) {
	q := r.txm.Resolve(ctx)

	const query = teamSelect + `
		WHERE invitation_id = (SELECT id FROM invitations WHERE token = $1)`

	return scanTeam(q.QueryRow(ctx, query, token))
}

// teamSelect es la proyeccion comun de la tabla teams.
const teamSelect = `
	SELECT id, tournament_id, COALESCE(invitation_id::text, ''), name, urbanization,
	       color_hex, captain_name, access_code, captain_pin_hash,
	       created_at_utc, updated_at_utc
	FROM teams`

// nullableInvitationID convierte "" en NULL (invitation_id es nullable).
func nullableInvitationID(id string) any {
	if id == "" {
		return nil
	}
	return id
}

// scanTeam mapea una fila de teams.
func scanTeam(row interface{ Scan(dest ...any) error }) (domain.Team, error) {
	var t domain.Team
	err := row.Scan(&t.ID, &t.TournamentID, &t.InvitationID, &t.Name, &t.Urbanization,
		&t.ColorHex, &t.CaptainName, &t.AccessCode, &t.CaptainPINHash,
		&t.CreatedAtUTC, &t.UpdatedAtUTC)
	if err != nil {
		if isNoRows(err) {
			return domain.Team{}, domain.ErrNotFound
		}
		return domain.Team{}, wrapDB("scan team", err)
	}
	return t, nil
}

// scanInvitation mapea una fila de invitations.
func scanInvitation(row interface{ Scan(dest ...any) error }) (domain.Invitation, error) {
	var inv domain.Invitation
	err := row.Scan(&inv.ID, &inv.TournamentID, &inv.Token, &inv.Urbanization,
		&inv.Status, &inv.RedeemedAtUTC, &inv.CreatedAtUTC)
	if err != nil {
		if isNoRows(err) {
			return domain.Invitation{}, contract.NotFound("la invitacion no existe")
		}
		return domain.Invitation{}, wrapDB("scan invitation", err)
	}
	return inv, nil
}

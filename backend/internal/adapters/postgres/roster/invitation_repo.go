package roster

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// InvitationRepo implementa el puerto de invitaciones del modulo roster.
type InvitationRepo struct {
	txm *postgres.TxManager
}

// NewInvitationRepo crea el repositorio de invitaciones.
func NewInvitationRepo(txm *postgres.TxManager) *InvitationRepo {
	return &InvitationRepo{txm: txm}
}

// Create inserta una invitacion y devuelve la fila persistida.
func (r *InvitationRepo) Create(ctx context.Context, inv domain.Invitation) (domain.Invitation, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		INSERT INTO invitations (id, tournament_id, token, urbanization, status, created_at_utc)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, tournament_id, token, urbanization, status, redeemed_at_utc, created_at_utc`

	var out domain.Invitation
	err := q.QueryRow(ctx, query,
		inv.ID, inv.TournamentID, inv.Token, inv.Urbanization, string(inv.Status), inv.CreatedAtUTC,
	).Scan(&out.ID, &out.TournamentID, &out.Token, &out.Urbanization, &out.Status, &out.RedeemedAtUTC, &out.CreatedAtUTC)
	if err != nil {
		if translated := translateInvitationInsertError(err); translated != err {
			return domain.Invitation{}, translated
		}
		return domain.Invitation{}, wrapDB("insert invitation", err)
	}
	return out, nil
}

// GetByID devuelve la invitacion por su identificador.
func (r *InvitationRepo) GetByID(ctx context.Context, id string) (domain.Invitation, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, token, urbanization, status, redeemed_at_utc, created_at_utc
		FROM invitations WHERE id = $1`

	return r.scanOne(ctx, q.QueryRow(ctx, query, id))
}

// GetByToken devuelve la invitacion por su token.
func (r *InvitationRepo) GetByToken(ctx context.Context, token string) (domain.Invitation, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, token, urbanization, status, redeemed_at_utc, created_at_utc
		FROM invitations WHERE token = $1`

	return r.scanOne(ctx, q.QueryRow(ctx, query, token))
}

// ListByTournament devuelve las invitaciones de un torneo, mas recientes primero.
func (r *InvitationRepo) ListByTournament(ctx context.Context, tournamentID string) ([]domain.Invitation, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, token, urbanization, status, redeemed_at_utc, created_at_utc
		FROM invitations
		WHERE tournament_id = $1
		ORDER BY created_at_utc DESC, token ASC`

	rows, err := q.Query(ctx, query, tournamentID)
	if err != nil {
		return nil, wrapDB("list invitations", err)
	}
	defer rows.Close()

	out := make([]domain.Invitation, 0, 8)
	for rows.Next() {
		var inv domain.Invitation
		if err := rows.Scan(&inv.ID, &inv.TournamentID, &inv.Token, &inv.Urbanization,
			&inv.Status, &inv.RedeemedAtUTC, &inv.CreatedAtUTC); err != nil {
			return nil, wrapDB("scan invitation", err)
		}
		out = append(out, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, wrapDB("list invitations rows", err)
	}
	return out, nil
}

// CountActive cuenta las invitaciones AVAILABLE de un torneo.
func (r *InvitationRepo) CountActive(ctx context.Context, tournamentID string) (int, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT COUNT(*) FROM invitations
		WHERE tournament_id = $1 AND status = 'AVAILABLE'`

	var count int
	if err := q.QueryRow(ctx, query, tournamentID).Scan(&count); err != nil {
		return 0, wrapDB("count active invitations", err)
	}
	return count, nil
}

// Revoke marca la invitacion como REVOKED.
func (r *InvitationRepo) Revoke(ctx context.Context, id string) error {
	q := r.txm.Resolve(ctx)

	const query = `UPDATE invitations SET status = 'REVOKED' WHERE id = $1 AND status = 'AVAILABLE'`

	tag, err := q.Exec(ctx, query, id)
	if err != nil {
		return wrapDB("revoke invitation", err)
	}
	if tag.RowsAffected() == 0 {
		return contract.NotFound("la invitacion no existe o ya no esta disponible")
	}
	return nil
}

// scanOne mapea una fila de invitacion ya leida.
func (r *InvitationRepo) scanOne(_ context.Context, row interface {
	Scan(dest ...any) error
}) (domain.Invitation, error) {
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

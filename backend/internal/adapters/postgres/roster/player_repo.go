package roster

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// PlayerRepo implementa el puerto de jugadores del modulo captain.
type PlayerRepo struct {
	txm *postgres.TxManager
}

// NewPlayerRepo crea el repositorio de jugadores.
func NewPlayerRepo(txm *postgres.TxManager) *PlayerRepo {
	return &PlayerRepo{txm: txm}
}

// InsertPlayer inserta un jugador en la plantilla.
func (r *PlayerRepo) InsertPlayer(ctx context.Context, player domain.Player) (domain.Player, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		INSERT INTO players (
			id, tournament_id, team_id, full_name, jersey_number,
			is_goalkeeper, is_captain, created_at_utc, updated_at_utc)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, tournament_id, team_id, full_name, jersey_number,
		          is_goalkeeper, is_captain, created_at_utc, updated_at_utc`

	var out domain.Player
	err := q.QueryRow(ctx, query,
		player.ID, player.TournamentID, player.TeamID, player.FullName, player.JerseyNumber,
		player.IsGoalkeeper, player.IsCaptain, player.CreatedAtUTC, player.UpdatedAtUTC,
	).Scan(&out.ID, &out.TournamentID, &out.TeamID, &out.FullName, &out.JerseyNumber,
		&out.IsGoalkeeper, &out.IsCaptain, &out.CreatedAtUTC, &out.UpdatedAtUTC)
	if err != nil {
		if translated := translatePlayerInsertError(err, player.JerseyNumber); translated != err {
			return domain.Player{}, translated
		}
		return domain.Player{}, wrapDB("insert player", err)
	}
	return out, nil
}

// ListPlayers devuelve la plantilla del equipo ordenada por dorsal.
func (r *PlayerRepo) ListPlayers(ctx context.Context, teamID string) ([]domain.Player, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, team_id, full_name, jersey_number,
		       is_goalkeeper, is_captain, created_at_utc, updated_at_utc
		FROM players WHERE team_id = $1
		ORDER BY jersey_number ASC`

	rows, err := q.Query(ctx, query, teamID)
	if err != nil {
		return nil, wrapDB("list players", err)
	}
	defer rows.Close()

	out := make([]domain.Player, 0, 12)
	for rows.Next() {
		var p domain.Player
		if err := rows.Scan(&p.ID, &p.TournamentID, &p.TeamID, &p.FullName, &p.JerseyNumber,
			&p.IsGoalkeeper, &p.IsCaptain, &p.CreatedAtUTC, &p.UpdatedAtUTC); err != nil {
			return nil, wrapDB("scan player", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, wrapDB("list players rows", err)
	}
	return out, nil
}

// CountPlayers cuenta los jugadores del equipo.
func (r *PlayerRepo) CountPlayers(ctx context.Context, teamID string) (int, error) {
	q := r.txm.Resolve(ctx)

	const query = `SELECT COUNT(*) FROM players WHERE team_id = $1`

	var count int
	if err := q.QueryRow(ctx, query, teamID).Scan(&count); err != nil {
		return 0, wrapDB("count players", err)
	}
	return count, nil
}

// FindPlayerByID busca un jugador por su identificador.
func (r *PlayerRepo) FindPlayerByID(ctx context.Context, id string) (domain.Player, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, tournament_id, team_id, full_name, jersey_number,
		       is_goalkeeper, is_captain, created_at_utc, updated_at_utc
		FROM players WHERE id = $1`

	return scanPlayer(q.QueryRow(ctx, query, id))
}

// UpdatePlayer actualiza los datos editables de un jugador.
func (r *PlayerRepo) UpdatePlayer(ctx context.Context, player domain.Player) error {
	q := r.txm.Resolve(ctx)

	const query = `
		UPDATE players SET
			full_name = $2, jersey_number = $3, is_goalkeeper = $4,
			is_captain = $5, updated_at_utc = $6
		WHERE id = $1`

	tag, err := q.Exec(ctx, query, player.ID, player.FullName, player.JerseyNumber,
		player.IsGoalkeeper, player.IsCaptain, player.UpdatedAtUTC)
	if err != nil {
		if translated := translatePlayerUpdateError(err, player.JerseyNumber); translated != err {
			return translated
		}
		return wrapDB("update player", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeletePlayer elimina un jugador de la plantilla.
func (r *PlayerRepo) DeletePlayer(ctx context.Context, id string) error {
	q := r.txm.Resolve(ctx)

	const query = `DELETE FROM players WHERE id = $1`

	tag, err := q.Exec(ctx, query, id)
	if err != nil {
		return wrapDB("delete player", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ClearCaptain desmarca al capitan actual del equipo.
//
// Debe ejecutarse en la misma transaccion que el marcado del nuevo capitan.
func (r *PlayerRepo) ClearCaptain(ctx context.Context, teamID string) error {
	q := r.txm.Resolve(ctx)

	const query = `UPDATE players SET is_captain = FALSE, updated_at_utc = now() WHERE team_id = $1 AND is_captain = TRUE`

	if _, err := q.Exec(ctx, query, teamID); err != nil {
		return wrapDB("clear captain", err)
	}
	return nil
}

// scanPlayer mapea una fila de players.
func scanPlayer(row interface{ Scan(dest ...any) error }) (domain.Player, error) {
	var p domain.Player
	err := row.Scan(&p.ID, &p.TournamentID, &p.TeamID, &p.FullName, &p.JerseyNumber,
		&p.IsGoalkeeper, &p.IsCaptain, &p.CreatedAtUTC, &p.UpdatedAtUTC)
	if err != nil {
		if isNoRows(err) {
			return domain.Player{}, domain.ErrNotFound
		}
		return domain.Player{}, wrapDB("scan player", err)
	}
	return p, nil
}

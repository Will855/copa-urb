package tournament

import (
	"context"
	"fmt"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// Update guarda la configuracion completa del torneo.
//
// updated_at_utc se actualiza explicitamente con now(): la tabla no tiene
// triggers, asi que la responsabilidad es de la aplicacion.
func (r *Repository) Update(ctx context.Context, t *domain.Tournament) (*domain.Tournament, error) {
	const sql = `
		UPDATE tournaments SET
			slug = $2,
			name = $3,
			status = $4,
			max_teams = $5,
			min_players = $6,
			max_players = $7,
			registration_deadline_utc = $8,
			half_duration_minutes = $9,
			clock_type = $10,
			timeouts_per_half = $11,
			accumulated_fouls_limit = $12,
			yellow_cards_suspension = $13,
			red_card_penalty_minutes = $14,
			tiebreakers = $15,
			updated_at_utc = now()
		WHERE id = $1
		RETURNING ` + columnasTorneo

	idArg, err := uuidArg(t.ID)
	if err != nil {
		return nil, err
	}

	row := r.txManager.Resolve(ctx).QueryRow(ctx, sql,
		idArg,
		t.Slug,
		t.Name,
		string(t.Status),
		t.MaxTeams,
		t.MinPlayers,
		t.MaxPlayers,
		t.RegistrationDeadlineUTC,
		t.HalfDurationMinutes,
		string(t.ClockType),
		t.TimeoutsPerHalf,
		t.AccumulatedFoulsLimit,
		t.YellowCardsSuspension,
		t.RedCardPenaltyMinutes,
		t.Tiebreakers,
	)

	saved, err := scanTournament(row)
	if err != nil {
		return nil, translateError(err, "no se pudo actualizar el torneo")
	}
	return saved, nil
}

// List devuelve los torneos que encajan en el filtro.
//
// El filtro de estado y el de texto se resuelven en SQL con parametros:
// nunca se concatena input en la consulta.
func (r *Repository) List(ctx context.Context, f uc.ListFilter) ([]domain.Tournament, error) {
	const sql = `
		SELECT ` + columnasTorneo + `
		FROM tournaments
		WHERE ($1::text IS NULL OR status = $1::text)
		  AND ($2::text = '' OR name ILIKE '%' || $2::text || '%' OR slug ILIKE '%' || $2::text || '%')
		ORDER BY created_at_utc DESC
		LIMIT $3 OFFSET $4`

	rows, err := r.txManager.Resolve(ctx).Query(ctx, sql,
		filterStatus(f.Status),
		f.Query,
		limitValue(f.Limit),
		offsetValue(f.Offset),
	)
	if err != nil {
		return nil, translateError(err, "no se pudo listar los torneos")
	}
	defer rows.Close()

	return collectTournaments(rows)
}

// ListActive devuelve los torneos vigentes, del mas reciente al mas antiguo.
//
// La usa el agregado de portada: un torneo DRAFT todavia no es visible,
// pero OPEN e IN_PROGRESS si.
func (r *Repository) ListActive(ctx context.Context, limit int) ([]domain.Tournament, error) {
	const sql = `
		SELECT ` + columnasTorneo + `
		FROM tournaments
		WHERE status IN ('OPEN', 'IN_PROGRESS')
		ORDER BY registration_deadline_utc ASC
		LIMIT $1`

	rows, err := r.txManager.Resolve(ctx).Query(ctx, sql, limitValue(limit))
	if err != nil {
		return nil, translateError(err, "no se pudieron listar los torneos activos")
	}
	defer rows.Close()

	return collectTournaments(rows)
}

// limitValue acota el limite de filas de un listado.
func limitValue(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 200 {
		return 200
	}
	return limit
}

// offsetValue normaliza el desplazamiento de un listado.
func offsetValue(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

// filterStatus convierte el filtro de estado a un valor parametrizable.
func filterStatus(status *domain.Status) any {
	if status == nil {
		return nil
	}
	return string(*status)
}

// collectTournaments recorre las filas y las mapea a entidades.
func collectTournaments(rows rowsIter) ([]domain.Tournament, error) {
	out := make([]domain.Tournament, 0)
	for rows.Next() {
		t, err := scanTournament(rows)
		if err != nil {
			return nil, translateError(err, "no se pudo mapear la fila del torneo")
		}
		out = append(out, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tournament: error al recorrer las filas: %w", err)
	}
	return out, nil
}

// rowsIter es el minimo comun entre pgx.Rows y los dobles de test.
type rowsIter interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

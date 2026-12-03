package tournament

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// scanTournament mapea una fila a la entidad de dominio.
//
// created_by_user_id es nullable, asi que se lee como pgtype.UUID para
// distinguir "sin creador" de "creador".
func scanTournament(row scanner) (*domain.Tournament, error) {
	var (
		t           domain.Tournament
		status      string
		clockType   string
		createdBy   pgtype.UUID
		tiebreakers []string
	)

	err := row.Scan(
		&t.ID,
		&t.Slug,
		&t.Name,
		&status,
		&createdBy,
		&t.MaxTeams,
		&t.MinPlayers,
		&t.MaxPlayers,
		&t.RegistrationDeadlineUTC,
		&t.HalfDurationMinutes,
		&clockType,
		&t.TimeoutsPerHalf,
		&t.AccumulatedFoulsLimit,
		&t.YellowCardsSuspension,
		&t.RedCardPenaltyMinutes,
		&tiebreakers,
		&t.CreatedAtUTC,
		&t.UpdatedAtUTC,
	)
	if err != nil {
		if isNoRows(err) {
			return nil, err
		}
		return nil, translateError(err, "no se pudo mapear la fila del torneo")
	}

	t.Status = domain.Status(status)
	t.ClockType = domain.ClockType(clockType)
	t.Tiebreakers = tiebreakers
	if createdBy.Valid {
		t.CreatedByUserID = uuid.UUID(createdBy.Bytes).String()
	}

	return &t, nil
}

// scanner es el minimo comun entre pgx.Row y pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// nullString convierte "" en NULL para las columnas nullable.
func nullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// isNoRows indica si el error es "no hay filas".
func isNoRows(err error) bool {
	return err == pgx.ErrNoRows
}

// translateError convierte errores de PostgreSQL en errores de aplicacion.
//
// La violacion de unicidad (23505) se traduce a CONFLICT: el frontend debe
// poder distinguir "el slug ya existe" de un fallo tecnico.
func translateError(err error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return contract.Conflict("ya existe un recurso con esos datos").WithCause(err)
		case "23514":
			return contract.Validation("la configuracion del torneo viola las reglas del esquema", map[string]any{
				"constraint": pgErr.ConstraintName,
			}).WithCause(err)
		case "23503":
			return contract.Validation("la referencia indicada no existe", map[string]any{
				"constraint": pgErr.ConstraintName,
			}).WithCause(err)
		}
	}
	return fmt.Errorf("tournament: %s: %w", msg, err)
}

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
// id y created_by_user_id son UUID: se leen como pgtype.UUID porque
// created_by_user_id es nullable (distinguir "sin creador" de "creador").
func scanTournament(row scanner) (*domain.Tournament, error) {
	var (
		t           domain.Tournament
		id          pgtype.UUID
		status      string
		clockType   string
		createdBy   pgtype.UUID
		tiebreakers []string
	)

	err := row.Scan(
		&id,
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

	t.ID = id.String()
	t.Status = domain.Status(status)
	t.ClockType = domain.ClockType(clockType)
	t.Tiebreakers = tiebreakers
	if createdBy.Valid {
		t.CreatedByUserID = createdBy.String()
	}

	return &t, nil
}

// scanner es el minimo comun entre pgx.Row y pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// uuidArg convierte un UUID en string a un valor parametrizable.
//
// pgx exige un valor que implemente UUIDValuer para las columnas uuid: un
// string suelto no se puede codificar en binario.
func uuidArg(id string) (any, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return nil, contract.Validation("el identificador no es un UUID valido", map[string]any{
			"id": id,
		})
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}

// nullUUIDArg devuelve NULL si el identificador viene vacio.
func nullUUIDArg(id string) (any, error) {
	if id == "" {
		return nil, nil
	}
	return uuidArg(id)
}

// isNoRows indica si el error es "no hay filas".
func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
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

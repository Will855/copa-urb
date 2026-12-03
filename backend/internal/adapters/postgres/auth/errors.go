// Package auth implementa el repositorio de autenticacion sobre PostgreSQL.
//
// Traduce errores de la base de datos a errores de aplicacion (contract)
// y nunca filtra el detalle tecnico al cliente.
package auth

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// uniqueViolation es el codigo SQLSTATE de violacion de unicidad.
const uniqueViolation = "23505"

// translateError convierte un error de pgx en un error de aplicacion.
//
// - no se encontraron filas -> NotFound;
// - violacion de unicidad -> Conflict;
// - cualquier otro -> Internal (el detalle queda en la causa).
func translateError(err error, message string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return contract.NotFound(message)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return contract.Conflict(message)
	}
	return fmt.Errorf("%s: %w", message, err)
}

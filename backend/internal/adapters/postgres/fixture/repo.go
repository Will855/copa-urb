// Package fixture implementa la persistencia del calendario de partidos
// sobre PostgreSQL (pgx v5, SQL tipado a mano, sin ORM).
package fixture

import (
	"context"
	"errors"
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/jackc/pgx/v5/pgconn"
)

// Repo es el repositorio de partidos, pares y eventos de la mesa.
type Repo struct {
	txManager *postgres.TxManager
}

// NewRepo crea el repositorio sobre el gestor de transacciones.
//
// El repositorio resuelve siempre la querier con txManager.Resolve(ctx):
// dentro de una transaccion usa la tx, fuera de ella usa el pool.
func NewRepo(txManager *postgres.TxManager) *Repo {
	return &Repo{txManager: txManager}
}

// Querier devuelve la querier activa para el contexto dado.
func (r *Repo) Querier(ctx context.Context) postgres.DBTX {
	return r.txManager.Resolve(ctx)
}

// translateError convierte errores de PostgreSQL en errores de contrato.
//
//   - 23505 (unique violation) -> CONFLICT
//   - 23503 (foreign key violation) -> VALIDATION (el equipo no pertenece
//     al torneo: es la FK compuesta (team_id, tournament_id))
//   - 23514 (check violation) -> VALIDATION
func translateError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return contract.Conflict("ya existe un registro con esos datos")
		case "23503":
			return contract.Validation("el equipo no pertenece al torneo", nil)
		case "23514":
			return contract.Validation("los datos del partido no cumplen las reglas del torneo", map[string]any{
				"constraint": pgErr.ConstraintName,
			})
		}
	}
	return fmt.Errorf("fixture: error de base de datos: %w", err)
}

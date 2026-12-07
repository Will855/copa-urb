// Package match implementa el repositorio de la mesa tecnica sobre Postgres.
//
// SQL tipado a mano con pgx v5: sin ORM, solo parametros ($1, $2...).
package match

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Repository persiste el estado del partido, sus eventos y la traza de
// mutaciones procesadas (idempotencia).
type Repository struct {
	txm *postgres.TxManager
}

// New crea el repositorio de la mesa tecnica.
func New(txm *postgres.TxManager) *Repository {
	return &Repository{txm: txm}
}

// q devuelve la querier a usar: la transaccion activa si la hay, el pool si no.
//
// Gracias a esto el mismo repositorio sirve para lecturas simples y para
// escrituras atomicas sin duplicar codigo.
func (r *Repository) q(ctx context.Context) postgres.DBTX {
	return r.txm.Resolve(ctx)
}

// parseUUID convierte un identificador de texto a UUID de Postgres.
//
// Un identificador invalido se traduce a "no encontrado": la ruta no debe
// revelar el formato interno de los ids.
func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, contract.NotFound("recurso no encontrado")
	}
	return id, nil
}

// isUniqueViolation indica si el error es una violacion de unicidad (23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// wrapDB envuelve un error de base de datos con contexto.
func wrapDB(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("match: %s: %w", op, err)
}

// Package standings implementa el repositorio de lectura del modulo
// standings sobre PostgreSQL.
//
// SQL a mano con pgx v5: sin ORM, solo parametros posicionales. Las
// consultas devuelven los datos CRUDOS (partidos, eventos, plantilla) y el
// calculo se hace en Go: a esta escala el calculo en memoria tarda menos de
// 1ms y evita mantener vistas materializadas.
package standings

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// Repository implementa la interfaz de lectura del modulo standings.
type Repository struct {
	txManager *postgres.TxManager
}

// NewRepository crea el repositorio.
func NewRepository(txManager *postgres.TxManager) *Repository {
	return &Repository{txManager: txManager}
}

// El repositorio cumple el contrato definido por el caso de uso.
var _ usecase.Repository = (*Repository)(nil)

// db es la querier a usar: transaccion activa si la hay, pool si no.
func (r *Repository) db(ctx context.Context) postgres.DBTX {
	return r.txManager.Resolve(ctx)
}

// notFound traduce el "no rows" de pgx al error de dominio del modulo.
func notFound(what string) error {
	return contract.NotFound(what + " no encontrado")
}

// esNoRows indica si el error es el "no rows" de pgx.
func esNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

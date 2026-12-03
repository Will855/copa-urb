// Package news implementa los repositorios PostgreSQL del modulo news.
//
// Contiene dos adaptadores: el CRUD de news_posts y el de lectura del
// agregado de portada (/home). Ambos usan postgres.DBTX resuelto desde el
// TxManager, de modo que participan de la transaccion activa si existe.
package news

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Repository es el adaptador PostgreSQL del puerto de noticias.
//
// Implementa news.Repository (internal/usecase/news).
type Repository struct {
	txm *postgres.TxManager
}

// NewRepository crea el repositorio de noticias.
func NewRepository(txm *postgres.TxManager) *Repository {
	return &Repository{txm: txm}
}

// q devuelve la querier a usar: transaccion activa o pool.
func (r *Repository) q(ctx context.Context) postgres.DBTX {
	return r.txm.Resolve(ctx)
}

// translateError traduce errores de PostgreSQL a errores de aplicacion.
//
// La violacion de unicidad del slug (23505) se traduce a CONFLICT: es el
// caso esperado cuando dos admins crean noticias con el mismo slug.
func translateError(err error, message string) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return contract.Conflict(message).WithDetails(map[string]any{
				"constraint": pgErr.ConstraintName,
			})
		case "23503":
			return contract.Validation(message, map[string]any{
				"constraint": pgErr.ConstraintName,
			})
		}
	}

	return fmt.Errorf("news: %s: %w", message, err)
}

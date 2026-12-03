package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TxManager implementa ports.TxManager sobre pgx.
//
// Garantiza atomicidad ACID para operaciones criticas: canje de invitacion,
// comandos de mesa tecnica, anulacion de eventos y sincronizacion offline.
type TxManager struct {
	pool *pgxpool.Pool
}

// NewTxManager crea el gestor de transacciones.
func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

// WithinTx ejecuta fn dentro de una transaccion.
//
// El nivel ReadCommitted, junto con los SELECT ... FOR UPDATE explicitos
// del dominio, serializa los comandos de mesa tecnica (doble dispositivo).
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("postgres: no se pudo iniciar la transaccion: %w", err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(context.WithoutCancel(ctx))
		}
	}()

	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: commit fallido: %w", err)
	}
	committed = true
	return nil
}

type txKey struct{}

// TxFrom extrae la transaccion activa del contexto, si existe.
func TxFrom(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

// Resolve devuelve la querier a usar: la transaccion activa si existe,
// o el pool en caso contrario.
//
// Permite que un mismo repositorio sirva lecturas simples (pool) y
// escrituras atomicas (transaccion) sin duplicar codigo.
func (m *TxManager) Resolve(ctx context.Context) DBTX {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return m.pool
}

// DBTX es el conjunto minimo de operaciones de base de datos que comparten
// *pgxpool.Pool y pgx.Tx.
type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

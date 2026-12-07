package auth

import (
	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
)

// Repository implementa el puerto de persistencia del modulo auth.
//
// Todas las operaciones usan txManager.Resolve(ctx): dentro de un WithinTx
// se ejecutan sobre la transaccion activa, lo que permite que la rotacion
// del refresh token sea atomica.
type Repository struct {
	txm *postgres.TxManager
}

// NewRepository crea el repositorio de autenticacion.
func NewRepository(txm *postgres.TxManager) *Repository {
	return &Repository{txm: txm}
}

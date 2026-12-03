package roster

import (
	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// CaptainRepo une los repositorios de equipos y jugadores para satisfacer el
// puerto captain.Repository con una sola dependencia.
type CaptainRepo struct {
	*TeamRepo
	*PlayerRepo
}

// NewCaptainRepo crea el repositorio del flujo de capitan.
func NewCaptainRepo(txm *postgres.TxManager) *CaptainRepo {
	return &CaptainRepo{TeamRepo: NewTeamRepo(txm), PlayerRepo: NewPlayerRepo(txm)}
}

// Verificacion en tiempo de compilacion: el repositorio debe satisfacer el
// puerto del caso de uso de capitan.
var _ captain.Repository = (*CaptainRepo)(nil)

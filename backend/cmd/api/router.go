package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

// NewRouter construye el router HTTP de la API.
//
// Se inyecta en main.go y se arma en el modulo de integracion.
func NewRouter(ctx context.Context, cfg *config.Config, log *slog.Logger) http.Handler {
	panic("router: pendiente de implementacion en la fase de integracion")
}

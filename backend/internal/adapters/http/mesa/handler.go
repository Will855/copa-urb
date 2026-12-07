// Package mesa expone la consola de mesa tecnica por HTTP.
//
// Los handlers son delgados: validan la peticion, delegan en el caso de uso
// y traducen el resultado. Ninguna regla de negocio vive aqui.
package mesa

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
)

// deviceHeader es el header que identifica el dispositivo operador.
const deviceHeader = "X-Device-ID"

// Service es el caso de uso que necesita el handler.
//
// La interfaz vive en el adaptador (consumer owns the interface): asi el
// handler se puede probar sin base de datos.
type Service interface {
	Claim(ctx context.Context, matchID string, role contract.OperatorRole, deviceID string) (*match.Match, error)
	Clock(ctx context.Context, cmd mesa.Command) (*mesa.CommandResult, error)
	AddEvent(ctx context.Context, cmd mesa.Command) (*mesa.CommandResult, error)
	Undo(ctx context.Context, cmd mesa.Command) (*mesa.CommandResult, error)
	Sync(ctx context.Context, matchID string, mutations []mesa.SyncMutation) ([]mesa.SyncResult, error)
	Now() time.Time
}

// Deps son las dependencias del handler de mesa.
type Deps struct {
	// Service es el caso de uso de mesa tecnica.
	Service Service
}

// Handler atiende los endpoints de la mesa tecnica.
type Handler struct {
	svc Service
}

// NewHandler crea el handler de mesa.
func NewHandler(deps Deps) *Handler {
	return &Handler{svc: deps.Service}
}

// deviceID extrae el identificador del dispositivo operador.
//
// El header es la fuente de verdad: el body puede traer un deviceId por
// comodidad del cliente offline, pero nunca reemplaza al header.
func deviceID(r *http.Request) (string, *contract.AppError) {
	id := strings.TrimSpace(r.Header.Get(deviceHeader))
	if id == "" {
		return "", contract.Validation("falta el header "+deviceHeader, map[string]any{
			"header": deviceHeader,
		})
	}
	return id, nil
}

// mutationID valida el client_mutation_id del comando.
//
// Es obligatorio y debe ser un UUID v4: es la clave de idempotencia.
func mutationID(value string) (string, *contract.AppError) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", contract.Validation("falta el clientMutationId", nil)
	}
	if _, err := uuid.Parse(v); err != nil {
		return "", contract.Validation("el clientMutationId debe ser un UUID", map[string]any{
			"clientMutationId": v,
		})
	}
	return v, nil
}

// operatorRole normaliza y valida el rol de operador de la peticion.
func operatorRole(value string) (contract.OperatorRole, *contract.AppError) {
	v := strings.ToUpper(strings.TrimSpace(value))
	if v == "" {
		return contract.OperatorClock, nil
	}
	role := contract.OperatorRole(v)
	if !role.Valid() {
		return "", contract.Validation("rol de operador invalido", map[string]any{
			"operatorRole": value,
		})
	}
	return role, nil
}

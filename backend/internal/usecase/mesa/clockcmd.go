package mesa

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Clock ejecuta un comando del cronometro del Operador 1.
//
// Comandos validos: START, PAUSE, SWITCH_PERIOD, TIMEOUT y FINISH.
func (s *Service) Clock(ctx context.Context, cmd Command) (*CommandResult, error) {
	switch cmd.Kind {
	case match.CommandStart, match.CommandPause, match.CommandSwitchPeriod,
		match.CommandTimeout, match.CommandFinish:
	default:
		return nil, contract.Validation("comando de reloj desconocido", map[string]any{
			"command": string(cmd.Kind),
		})
	}
	return s.applyCommand(ctx, cmd)
}

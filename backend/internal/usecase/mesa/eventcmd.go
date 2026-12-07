package mesa

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// AddEvent registra un evento de acta del Operador 2.
//
// Comandos validos: GOAL, FOUL, YELLOW y RED.
func (s *Service) AddEvent(ctx context.Context, cmd Command) (*CommandResult, error) {
	switch cmd.Kind {
	case match.CommandGoal, match.CommandFoul, match.CommandYellow, match.CommandRed:
	default:
		return nil, contract.Validation("comando de evento desconocido", map[string]any{
			"command": string(cmd.Kind),
		})
	}
	return s.applyCommand(ctx, cmd)
}

// Undo anula logicamente un evento del acta y revierte el marcador.
func (s *Service) Undo(ctx context.Context, cmd Command) (*CommandResult, error) {
	if cmd.Kind != match.CommandUndo {
		return nil, contract.Validation("comando de anulacion desconocido", map[string]any{
			"command": string(cmd.Kind),
		})
	}
	return s.applyCommand(ctx, cmd)
}

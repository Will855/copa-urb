package mesa

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// resolveRole determina el rol efectivo del dispositivo y comprueba la
// segregacion dual.
//
// El rol efectivo es el que el dispositivo tiene RECLAMADO: un dispositivo
// que opera el reloj no puede enviar comandos de eventos (y al reves).
//
// Devuelve el rol con el que se ejecutara el comando.
func (s *Service) resolveRole(ctx context.Context, m *match.Match, cmd Command) (contract.OperatorRole, error) {
	p, _ := ports.PrincipalFrom(ctx)
	if p.Role == contract.RoleAdmin {
		return contract.OperatorAdmin, nil
	}

	requested := cmd.OperatorRole
	if requested == "" {
		requested = contract.OperatorClock
	}
	if requested == contract.OperatorAdmin {
		return "", contract.Forbidden("solo un administrador puede operar en el rol ADMIN")
	}
	if !requested.Valid() {
		return "", contract.Validation("rol de operador invalido", map[string]any{
			"operatorRole": string(cmd.OperatorRole),
		})
	}

	switch {
	case m.DeviceHoldsRole(contract.OperatorClock, cmd.DeviceID):
		if requested != contract.OperatorClock {
			return "", contract.Forbidden("el dispositivo no opera en el rol solicitado")
		}
		return contract.OperatorClock, nil
	case m.DeviceHoldsRole(contract.OperatorEvents, cmd.DeviceID):
		if requested != contract.OperatorEvents {
			return "", contract.Forbidden("el dispositivo no opera en el rol solicitado")
		}
		return contract.OperatorEvents, nil
	}

	// El dispositivo aun no tiene rol: puede reclamar el solicitado si el rol
	// esta libre. Si lo tiene otro dispositivo, se rechaza.
	if holder := m.RoleHolder(requested); holder != "" && holder != cmd.DeviceID {
		return "", contract.Forbidden("el rol de mesa ya esta reclamado por otro dispositivo")
	}
	m.SetRoleHolder(requested, cmd.DeviceID)
	return requested, nil
}

// Claim reclama un rol de mesa para un dispositivo.
//
// Si el rol ya lo tiene otro dispositivo la peticion se rechaza con
// conflicto: la mesa tecnica no admite dos tablets en el mismo rol.
func (s *Service) Claim(ctx context.Context, matchID string, role contract.OperatorRole, deviceID string) (*match.Match, error) {
	if deviceID == "" {
		return nil, contract.Validation("falta el identificador del dispositivo", nil)
	}
	if role != contract.OperatorClock && role != contract.OperatorEvents {
		return nil, contract.Validation("rol de mesa invalido", map[string]any{
			"operatorRole": string(role),
		})
	}

	var claimed *match.Match
	err := s.withinTx(ctx, func(ctx context.Context) error {
		m, err := s.repo.LockMatch(ctx, matchID)
		if err != nil {
			return err
		}
		if holder := m.RoleHolder(role); holder != "" && holder != deviceID {
			return match.ErrRoleTaken
		}
		claimed, err = s.repo.ClaimRole(ctx, matchID, role, deviceID, s.now())
		return err
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

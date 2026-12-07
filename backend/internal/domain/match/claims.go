package match

import "github.com/copaurb/futsalpro/backend/internal/shared/contract"

// CommandKind identifica el comando de mesa tecnica.
type CommandKind string

const (
	CommandStart        CommandKind = "START"
	CommandPause        CommandKind = "PAUSE"
	CommandSwitchPeriod CommandKind = "SWITCH_PERIOD"
	CommandTimeout      CommandKind = "TIMEOUT"
	CommandFinish       CommandKind = "FINISH"
	CommandGoal         CommandKind = "GOAL"
	CommandFoul         CommandKind = "FOUL"
	CommandYellow       CommandKind = "YELLOW"
	CommandRed          CommandKind = "RED"
	CommandUndo         CommandKind = "UNDO"
)

// clockCommands son los comandos exclusivos del Operador 1 (reloj).
var clockCommands = map[CommandKind]bool{
	CommandStart:        true,
	CommandPause:        true,
	CommandSwitchPeriod: true,
	CommandTimeout:      true,
	CommandFinish:       true,
}

// eventsCommands son los comandos exclusivos del Operador 2 (eventos).
var eventsCommands = map[CommandKind]bool{
	CommandGoal:   true,
	CommandFoul:   true,
	CommandYellow: true,
	CommandRed:    true,
	CommandUndo:   true,
}

// AuthorizeCommand aplica la segregacion dual de comandos.
//
// Operador 1 (CLOCK): cronometro, periodo, timeout y cierre.
// Operador 2 (EVENTS): goles, faltas, tarjetas y deshacer.
// ADMIN: todo.
//
// La segregacion vive en el dominio, no en el handler HTTP.
func AuthorizeCommand(role contract.OperatorRole, cmd CommandKind) error {
	switch role {
	case contract.OperatorAdmin:
		return nil
	case contract.OperatorClock:
		if clockCommands[cmd] {
			return nil
		}
	case contract.OperatorEvents:
		if eventsCommands[cmd] {
			return nil
		}
	}
	return ErrCommandForbidden("el rol de operador no esta autorizado para este comando")
}

// RoleHolder devuelve el dispositivo que tiene reclamado el rol indicado.
func (m *Match) RoleHolder(role contract.OperatorRole) string {
	switch role {
	case contract.OperatorClock:
		return m.ClockOperatorDeviceID
	case contract.OperatorEvents:
		return m.EventsOperatorDeviceID
	}
	return ""
}

// SetRoleHolder registra el dispositivo que reclama un rol.
func (m *Match) SetRoleHolder(role contract.OperatorRole, deviceID string) {
	switch role {
	case contract.OperatorClock:
		m.ClockOperatorDeviceID = deviceID
	case contract.OperatorEvents:
		m.EventsOperatorDeviceID = deviceID
	}
}

// ClearRoleHolder libera el rol si lo tenia el dispositivo indicado.
func (m *Match) ClearRoleHolder(role contract.OperatorRole, deviceID string) {
	if m.RoleHolder(role) == deviceID {
		m.SetRoleHolder(role, "")
	}
}

// DeviceHoldsRole indica si el dispositivo tiene reclamado el rol.
func (m *Match) DeviceHoldsRole(role contract.OperatorRole, deviceID string) bool {
	if deviceID == "" {
		return false
	}
	return m.RoleHolder(role) == deviceID
}

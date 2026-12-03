package mesa

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// applyCommand aplica un comando de mesa de forma atomica.
//
// La idempotencia se resuelve dentro de la misma transaccion: si el
// client_mutation_id ya existe, se devuelve el resultado previo sin tocar el
// estado del partido.
func (s *Service) applyCommand(ctx context.Context, cmd Command) (*CommandResult, error) {
	res, err := s.runMutation(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res.Rejection != nil {
		return res, res.Rejection
	}
	// El lote de /sync distingue el rechazo; un comando directo lo informa
	// como error al operador.
	if res.MutationStatus == MutationRejectedMatchFinished {
		return res, match.ErrMatchFinished
	}
	return res, nil
}

// runMutation aplica un comando dentro de una transaccion y publica los
// eventos de dominio despues del commit.
//
// A diferencia de applyCommand, no convierte un rechazo de negocio en error:
// el lote de /sync necesita registrar el rechazo y seguir adelante.
func (s *Service) runMutation(ctx context.Context, cmd Command) (*CommandResult, error) {
	var res *CommandResult
	err := s.withinTx(ctx, func(ctx context.Context) error {
		r, err := s.applyInTx(ctx, cmd)
		if err != nil {
			return err
		}
		res = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.publish(res)
	return res, nil
}

// applyInTx es el corazon del comando: bloquea el partido, comprueba la
// idempotencia, aplica la regla de dominio y persiste todo junto.
func (s *Service) applyInTx(ctx context.Context, cmd Command) (*CommandResult, error) {
	now := s.now()

	m, err := s.repo.LockMatch(ctx, cmd.MatchID)
	if err != nil {
		return nil, err
	}

	// Idempotencia: una mutacion ya procesada devuelve su resultado previo.
	rec, err := s.repo.FindMutation(ctx, cmd.ClientMutationID)
	if err != nil {
		return nil, err
	}
	if rec != nil {
		return s.resultFromRecord(m, rec), nil
	}

	role, err := s.resolveRole(ctx, m, cmd)
	if err != nil {
		return nil, err
	}
	if err := match.AuthorizeCommand(role, cmd.Kind); err != nil {
		return nil, err
	}

	// Partido cerrado: la mutacion tardia se marca y NO rompe el lote.
	if m.Status == match.StatusFinished && role != contract.OperatorAdmin {
		late := MutationRecord{
			ClientMutationID:   cmd.ClientMutationID,
			MatchID:            m.ID,
			OperatorRole:       role,
			CommandType:        string(cmd.Kind),
			DeviceID:           cmd.DeviceID,
			Status:             MutationRejectedMatchFinished,
			ResultStateVersion: m.StateVersion,
			ProcessedAtUTC:     now,
		}
		if err := s.repo.InsertMutation(ctx, late); err != nil {
			return nil, err
		}
		return &CommandResult{
			Match:          m,
			MutationStatus: MutationRejectedMatchFinished,
			StateVersion:   m.StateVersion,
		}, nil
	}

	rules, err := s.rulesFor(ctx, m)
	if err != nil {
		return nil, err
	}

	res, err := s.applyDomain(ctx, m, cmd, role, rules, now)
	if err != nil {
		return s.reject(ctx, m, cmd, role, now, err)
	}

	// Todo el comando se persiste en la misma transaccion: marcador, reloj,
	// evento del acta y traza de idempotencia.
	m.StateVersion++
	if err := s.repo.SaveMatch(ctx, m); err != nil {
		return nil, err
	}
	if res.PersistEvent && res.Event != nil {
		ev := *res.Event
		ev.MatchID = m.ID
		ev.TournamentID = m.TournamentID
		ev.ClientMutationID = cmd.ClientMutationID
		ev.DeviceID = cmd.DeviceID
		ev.RecordedByUserID = s.userID(ctx)
		ev.OccurredAtUTC = now
		saved, err := s.repo.InsertEvent(ctx, ev)
		if err != nil {
			return nil, err
		}
		res.Event = &saved
	}
	applied := MutationRecord{
		ClientMutationID:   cmd.ClientMutationID,
		MatchID:            m.ID,
		OperatorRole:       role,
		CommandType:        string(cmd.Kind),
		DeviceID:           cmd.DeviceID,
		Status:             MutationApplied,
		ResultStateVersion: m.StateVersion,
		ProcessedAtUTC:     now,
	}
	if err := s.repo.InsertMutation(ctx, applied); err != nil {
		return nil, err
	}
	res.MutationStatus = MutationApplied
	res.StateVersion = m.StateVersion
	return res, nil
}

// reject registra un rechazo de negocio como mutacion procesada.
//
// El rechazo no rompe el lote: queda traza para que el cliente vea el
// resultado y no reintente el mismo client_mutation_id.
func (s *Service) reject(ctx context.Context, m *match.Match, cmd Command, role contract.OperatorRole, now time.Time, cause error) (*CommandResult, error) {
	ae := contract.AsAppError(cause)
	switch ae.Code {
	case contract.ErrValidation, contract.ErrConflict, contract.ErrInvalidState:
	default:
		return nil, cause
	}
	rec := MutationRecord{
		ClientMutationID:   cmd.ClientMutationID,
		MatchID:            m.ID,
		OperatorRole:       role,
		CommandType:        string(cmd.Kind),
		DeviceID:           cmd.DeviceID,
		Status:             MutationRejectedConflict,
		ResultStateVersion: m.StateVersion,
		ProcessedAtUTC:     now,
	}
	if err := s.repo.InsertMutation(ctx, rec); err != nil {
		return nil, err
	}
	return &CommandResult{
		Match:          m,
		MutationStatus: MutationRejectedConflict,
		StateVersion:   m.StateVersion,
		Rejection:      cause,
	}, nil
}

// resultFromRecord reconstruye el resultado de una mutacion ya procesada.
func (s *Service) resultFromRecord(m *match.Match, rec *MutationRecord) *CommandResult {
	return &CommandResult{
		Match:          m,
		MutationStatus: rec.Status,
		StateVersion:   rec.ResultStateVersion,
		Duplicate:      true,
	}
}

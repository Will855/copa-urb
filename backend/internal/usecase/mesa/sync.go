package mesa

import (
	"context"
	"sort"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// SyncMutation es una mutacion de la cola offline del dispositivo.
//
// El lote se aplica en orden cronologico local (client_occurred_at_ms) para
// reconstruir la secuencia real de lo ocurrido en cancha.
type SyncMutation struct {
	ClientMutationID string
	Kind             match.CommandKind
	OperatorRole     contract.OperatorRole
	DeviceID         string

	ClientOccurredAtMS  int64
	LocalMatchElapsedMS int64

	TeamID      string
	PlayerID    string
	EventID     string
	MVPPlayerID string
}

// SyncResult es el resultado de una mutacion del lote.
type SyncResult struct {
	ClientMutationID string
	Status           MutationStatus
	StateVersion     int64
	Duplicate        bool
	Message          string
}

// Sync aplica un lote de mutaciones offline.
//
// Reglas:
//   - Se aplican en orden cronologico local.
//   - Cada mutacion es idempotente por client_mutation_id: si ya se proceso,
//     se omite y se devuelve el resultado previo.
//   - Una mutacion tardia sobre un partido cerrado se marca como
//     REJECTED_MATCH_FINISHED y NO rompe el lote.
//   - Un rechazo de negocio se marca como REJECTED_CONFLICT y tampoco rompe
//     el lote: el resto del lote sigue aplicandose.
func (s *Service) Sync(ctx context.Context, matchID string, mutations []SyncMutation) ([]SyncResult, error) {
	ordered := make([]SyncMutation, len(mutations))
	copy(ordered, mutations)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].ClientOccurredAtMS < ordered[j].ClientOccurredAtMS
	})

	results := make([]SyncResult, 0, len(ordered))
	for _, mu := range ordered {
		cmd := Command{
			MatchID:             matchID,
			Kind:                mu.Kind,
			ClientMutationID:    mu.ClientMutationID,
			DeviceID:            mu.DeviceID,
			OperatorRole:        mu.OperatorRole,
			ClientOccurredAtMS:  mu.ClientOccurredAtMS,
			LocalMatchElapsedMS: mu.LocalMatchElapsedMS,
			TeamID:              mu.TeamID,
			PlayerID:            mu.PlayerID,
			EventID:             mu.EventID,
			MVPPlayerID:         mu.MVPPlayerID,
		}

		res, err := s.runMutation(ctx, cmd)
		if err != nil {
			ae := contract.AsAppError(err)
			switch ae.Code {
			case contract.ErrValidation, contract.ErrConflict, contract.ErrInvalidState,
				contract.ErrForbidden, contract.ErrNotFound:
				// Rechazo de negocio: el lote continua.
				results = append(results, SyncResult{
					ClientMutationID: mu.ClientMutationID,
					Status:           MutationRejectedConflict,
					StateVersion:     s.stateVersion(ctx, matchID),
					Message:          ae.Message,
				})
				continue
			}
			return nil, err
		}

		msg := ""
		if res.Rejection != nil {
			msg = contract.AsAppError(res.Rejection).Message
		}
		results = append(results, SyncResult{
			ClientMutationID: mu.ClientMutationID,
			Status:           res.MutationStatus,
			StateVersion:     res.StateVersion,
			Duplicate:        res.Duplicate,
			Message:          msg,
		})
	}
	return results, nil
}

// stateVersion lee la version de estado actual del partido (best effort).
func (s *Service) stateVersion(ctx context.Context, matchID string) int64 {
	m, err := s.repo.MatchByID(ctx, matchID)
	if err != nil {
		return 0
	}
	return m.StateVersion
}

package match

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
)

// FindMutation busca una mutacion ya procesada.
//
// Es la base de la idempotencia: si el client_mutation_id ya existe, el
// comando se omite y se devuelve el resultado previo.
func (r *Repository) FindMutation(ctx context.Context, clientMutationID string) (*mesa.MutationRecord, error) {
	id, err := parseUUID(clientMutationID)
	if err != nil {
		return nil, err
	}
	var rec mesa.MutationRecord
	var operatorRole, status string
	var stateVersion pgtype.Int8

	err = r.q(ctx).QueryRow(ctx, `
		SELECT client_mutation_id::text, match_id::text, operator_role, command_type,
			device_id, status, result_state_version, processed_at_utc
		FROM processed_mutations
		WHERE client_mutation_id = $1`, id).Scan(
		&rec.ClientMutationID, &rec.MatchID, &operatorRole, &rec.CommandType,
		&rec.DeviceID, &status, &stateVersion, &rec.ProcessedAtUTC)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, wrapDB("no se pudo leer la mutacion procesada", err)
	}

	rec.OperatorRole = contractOperatorRole(operatorRole)
	rec.Status = mesa.MutationStatus(status)
	rec.ResultStateVersion = int8Value(stateVersion)
	return &rec, nil
}

// InsertMutation registra una mutacion procesada.
//
// El ON CONFLICT hace idempotente la operacion: si dos tablets reintentan
// la misma mutacion a la vez, solo se persiste una vez.
func (r *Repository) InsertMutation(ctx context.Context, rec mesa.MutationRecord) error {
	id, err := parseUUID(rec.ClientMutationID)
	if err != nil {
		return err
	}
	matchID, err := parseUUID(rec.MatchID)
	if err != nil {
		return err
	}
	var stateVersion any
	if rec.ResultStateVersion > 0 {
		stateVersion = rec.ResultStateVersion
	}
	_, err = r.q(ctx).Exec(ctx, `
		INSERT INTO processed_mutations (
			client_mutation_id, match_id, operator_role, command_type,
			device_id, status, result_state_version, processed_at_utc
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (client_mutation_id) DO NOTHING`,
		id,
		matchID,
		string(rec.OperatorRole),
		rec.CommandType,
		rec.DeviceID,
		string(rec.Status),
		stateVersion,
		rec.ProcessedAtUTC.UTC(),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil
		}
		return wrapDB("no se pudo registrar la mutacion procesada", err)
	}
	return nil
}

// contractOperatorRole convierte el rol persistido al tipo del contrato.
func contractOperatorRole(value string) contract.OperatorRole {
	return contract.OperatorRole(value)
}

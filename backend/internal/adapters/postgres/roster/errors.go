// Package roster implementa los repositorios de Postgres del modulo roster
// (invitaciones, equipos y jugadores).
package roster

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// uniqueViolationCode es el codigo SQLSTATE de violacion de unicidad.
const uniqueViolationCode = "23505"

// Nombres de las constraints de unicidad del esquema (migrations/0001).
const (
	constraintTeamName       = "teams_tournament_id_name_key"
	constraintTeamAccessCode = "teams_tournament_id_access_code_key"
	constraintPlayerJersey   = "players_team_id_jersey_number_key"
	constraintSingleCaptain  = "uq_players_single_captain_per_team"
	constraintInvitationToken = "invitations_token_key"
)

// isUniqueViolation indica si el error es una violacion de unicidad.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}

// constraintOf devuelve el nombre de la constraint violada, si la hay.
func constraintOf(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return ""
}

// isNoRows indica si el error es "no rows" de pgx.
func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// translateInvitationInsertError traduce los errores del INSERT de invitations.
func translateInvitationInsertError(err error) error {
	if !isUniqueViolation(err) {
		return err
	}
	if constraintOf(err) == constraintInvitationToken {
		return domain.ErrTokenCollision
	}
	return contract.Conflict("ya existe una invitacion con esos datos")
}

// translateTeamInsertError traduce los errores de unicidad del INSERT de teams.
func translateTeamInsertError(err error, teamName string) error {
	if !isUniqueViolation(err) {
		return err
	}
	switch constraintOf(err) {
	case constraintTeamName:
		return domain.ErrDuplicateTeamName(teamName)
	case constraintTeamAccessCode:
		return domain.ErrAccessCodeCollision
	default:
		return contract.Conflict("ya existe un equipo con esos datos en este torneo")
	}
}

// translatePlayerInsertError traduce los errores de unicidad del INSERT de players.
func translatePlayerInsertError(err error, jerseyNumber int) error {
	if !isUniqueViolation(err) {
		return err
	}
	switch constraintOf(err) {
	case constraintPlayerJersey:
		return domain.ErrDuplicateJersey(jerseyNumber)
	case constraintSingleCaptain:
		return contract.Conflict("el equipo ya tiene un capitan")
	default:
		return contract.Conflict("ya existe un jugador con esos datos en este equipo")
	}
}

// translatePlayerUpdateError traduce los errores de unicidad del UPDATE de players.
func translatePlayerUpdateError(err error, jerseyNumber int) error {
	if !isUniqueViolation(err) {
		return err
	}
	switch constraintOf(err) {
	case constraintPlayerJersey:
		return domain.ErrDuplicateJersey(jerseyNumber)
	case constraintSingleCaptain:
		return contract.Conflict("el equipo ya tiene un capitan")
	default:
		return contract.Conflict("no se pudo actualizar el jugador")
	}
}

// wrapDB envuelve un error tecnico de base de datos con contexto.
func wrapDB(op string, err error) error {
	return fmt.Errorf("roster/postgres: %s: %w", op, err)
}

// domainNotFound construye el error de recurso inexistente.
func domainNotFound() error {
	return contract.NotFound("el recurso no existe")
}

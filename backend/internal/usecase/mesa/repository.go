package mesa

import (
	"context"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// MutationStatus es el estado final de una mutacion procesada.
type MutationStatus string

const (
	// MutationApplied: la mutacion se aplico y sus efectos son definitivos.
	MutationApplied MutationStatus = "APPLIED"
	// MutationRejectedConflict: la mutacion choco con el estado actual.
	MutationRejectedConflict MutationStatus = "REJECTED_CONFLICT"
	// MutationRejectedMatchFinished: la mutacion llego tarde (partido cerrado).
	MutationRejectedMatchFinished MutationStatus = "REJECTED_MATCH_FINISHED"
)

// MutationRecord es la traza de una mutacion ya procesada.
//
// Es la base de la idempotencia: la clave primaria es el client_mutation_id
// que genera el dispositivo al tocar el boton en cancha.
type MutationRecord struct {
	ClientMutationID   string
	MatchID            string
	OperatorRole       contract.OperatorRole
	CommandType        string
	DeviceID           string
	Status             MutationStatus
	ResultStateVersion int64
	ProcessedAtUTC     time.Time
}

// Repository es el puerto de persistencia del modulo mesa.
//
// Lo implementa el adaptador de Postgres. Todas las operaciones se ejecutan
// con la querier resuelta por el TxManager, de modo que dentro de un
// WithinTx todas comparten la misma transaccion.
type Repository interface {
	// MatchByID lee el partido sin bloquearlo.
	MatchByID(ctx context.Context, matchID string) (*match.Match, error)
	// LockMatch lee el partido con bloqueo pesimista (SELECT ... FOR UPDATE).
	LockMatch(ctx context.Context, matchID string) (*match.Match, error)
	// SaveMatch persiste el estado completo del partido.
	SaveMatch(ctx context.Context, m *match.Match) error
	// ClaimRole registra el dispositivo que reclama un rol de mesa.
	ClaimRole(ctx context.Context, matchID string, role contract.OperatorRole, deviceID string, now time.Time) (*match.Match, error)
	// InsertEvent inserta un evento del acta y devuelve el evento persistido
	// (con el id generado por la base de datos).
	InsertEvent(ctx context.Context, ev match.MatchEvent) (match.MatchEvent, error)
	// EventByID lee un evento del acta.
	EventByID(ctx context.Context, eventID string) (*match.MatchEvent, error)
	// VoidEvent anula logicamente un evento (voided_at_utc).
	VoidEvent(ctx context.Context, eventID, userID string, now time.Time) error
	// FindMutation busca una mutacion ya procesada (idempotencia).
	FindMutation(ctx context.Context, clientMutationID string) (*MutationRecord, error)
	// InsertMutation registra una mutacion procesada.
	InsertMutation(ctx context.Context, rec MutationRecord) error
	// PlayerCards cuenta las tarjetas no anuladas de un jugador en el partido.
	PlayerCards(ctx context.Context, matchID, playerID string) (yellows int, reds int, err error)
	// TeamOfPlayer resuelve el equipo de un jugador del torneo.
	TeamOfPlayer(ctx context.Context, tournamentID, playerID string) (string, error)
}

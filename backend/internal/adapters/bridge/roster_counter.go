// Package bridge contiene los adaptadores puente de la fase de integracion.
//
// Resuelven las interfaces cruzadas entre modulos ("consumer owns the
// interface") sin tocar la logica interna de ninguno: son adaptadores de
// infraestructura, por eso pueden hacer SQL o llamar a otro caso de uso.
package bridge

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// RosterCounterBridge implementa tournament.RosterCounter.
//
// El metodo de la interfaz se llama CountPlayersInTeam, pero su parametro es
// el tournament_id y su semantica documentada es "cuantos jugadores hay
// inscritos actualmente en las plantillas del torneo". El repositorio de
// roster cuenta por EQUIPO, asi que aqui se cuenta por TORNEO.
type RosterCounterBridge struct {
	txm *postgres.TxManager
}

// NewRosterCounter crea el puente.
func NewRosterCounter(txm *postgres.TxManager) *RosterCounterBridge {
	return &RosterCounterBridge{txm: txm}
}

// CountPlayersInTeam devuelve el numero de jugadores del torneo.
func (b *RosterCounterBridge) CountPlayersInTeam(ctx context.Context, tournamentID string) (int, error) {
	// Un id que no es UUID no puede existir en la tabla: se responde 0 en
	// lugar de dejar que Postgres aborte con un error de sintaxis (la
	// comprobacion de max_players no debe fallar por un id mal formado).
	if _, err := uuid.Parse(tournamentID); err != nil {
		return 0, nil
	}

	const query = `SELECT COUNT(*) FROM players WHERE tournament_id = $1`

	var total int
	if err := b.txm.Resolve(ctx).QueryRow(ctx, query, tournamentID).Scan(&total); err != nil {
		return 0, fmt.Errorf("bridge: no se pudieron contar los jugadores del torneo: %w", err)
	}
	return total, nil
}

// compile-time check: el puente cumple la interfaz del modulo tournament.
var _ tournament.RosterCounter = (*RosterCounterBridge)(nil)

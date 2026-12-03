package bridge

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// MatchRulesBridge implementa match.TournamentRulesProvider.
//
// Traduce la configuracion maestra del torneo (dominio tournament) a las
// reglas que consume la mesa tecnica (dominio match). Los dos dominios no
// se importan entre si: este adaptador es el unico punto de traduccion.
type MatchRulesBridge struct {
	tournaments *tournament.Service
}

// NewMatchRules crea el puente.
func NewMatchRules(tournaments *tournament.Service) *MatchRulesBridge {
	return &MatchRulesBridge{tournaments: tournaments}
}

// GetRules devuelve las reglas de juego del torneo.
//
// El tipo de reloj viaja como texto ("RUNNING" / "STOPPAGE") en ambos
// dominios, por lo que la conversion es directa.
func (b *MatchRulesBridge) GetRules(ctx context.Context, tournamentID string) (match.Rules, error) {
	t, err := b.tournaments.GetByID(ctx, tournamentID)
	if err != nil {
		return match.Rules{}, err
	}

	return match.Rules{
		HalfDurationMinutes:   t.HalfDurationMinutes,
		TimeoutsPerHalf:       t.TimeoutsPerHalf,
		AccumulatedFoulsLimit: t.AccumulatedFoulsLimit,
		YellowCardsSuspension: t.YellowCardsSuspension,
		RedCardPenaltyMinutes: t.RedCardPenaltyMinutes,
		ClockType:             match.ClockType(t.ClockType),
	}, nil
}

// compile-time check: el puente cumple la interfaz del dominio match.
var _ match.TournamentRulesProvider = (*MatchRulesBridge)(nil)

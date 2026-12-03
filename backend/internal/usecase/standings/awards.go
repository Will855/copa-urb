package standings

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/domain/standings"
)

// GetAwards devuelve el cuadro de honor del torneo: Pichichi, Valla Menos
// Vencida y MVP del Torneo.
func (s *Service) GetAwards(ctx context.Context, slug string) (*AwardsResult, error) {
	tournament, err := s.repo.TournamentBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	key := awardsCacheKey(tournament.ID)
	if cached, ok := s.readAwards(ctx, key); ok {
		return cached, nil
	}

	stats, err := s.playerStats(ctx, tournament)
	if err != nil {
		return nil, err
	}

	result := &AwardsResult{
		TournamentID:      tournament.ID,
		TournamentName:    tournament.Name,
		Pichichi:          []standings.Award{},
		VallaMenosVencida: []standings.Award{},
		MVPTorneo:         []standings.Award{},
	}

	for _, award := range standings.ComputeAwards(stats, standings.DefaultAwardsLimit) {
		switch award.Type {
		case standings.AwardPichichi:
			result.Pichichi = append(result.Pichichi, award)
		case standings.AwardVallaMenosVencida:
			result.VallaMenosVencida = append(result.VallaMenosVencida, award)
		case standings.AwardMVPTorneo:
			result.MVPTorneo = append(result.MVPTorneo, award)
		}
	}

	s.writeAwards(ctx, key, result)
	return result, nil
}

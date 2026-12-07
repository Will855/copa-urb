package standings

import (
	"context"
	"encoding/json"

	"github.com/copaurb/futsalpro/backend/internal/domain/standings"
	"github.com/copaurb/futsalpro/backend/internal/platform/logger"
)

// CacheKeyPrefix es el prefijo de todas las claves de cache del modulo.
//
// El prefijo permite invalidar de una vez todas las vistas de un torneo con
// DeletePrefix("standings:<tournamentId>").
const CacheKeyPrefix = "standings:"

// standingsCacheKey es la clave de la tabla de posiciones.
func standingsCacheKey(tournamentID string) string {
	return CacheKeyPrefix + tournamentID
}

// playersCacheKey es la clave del directorio de jugadores con stats.
func playersCacheKey(tournamentID string) string {
	return CacheKeyPrefix + tournamentID + ":players"
}

// awardsCacheKey es la clave del cuadro de honor.
func awardsCacheKey(tournamentID string) string {
	return CacheKeyPrefix + tournamentID + ":awards"
}

// playerEventsCacheKey es la clave del reporte de un jugador.
//
// Comparte prefijo con el resto de vistas del torneo: un gol o una
// anulacion invalidan tambien los reportes de sus jugadores.
func playerEventsCacheKey(tournamentID, playerID string) string {
	return CacheKeyPrefix + tournamentID + ":player-events:" + playerID
}

// readRows lee la tabla de posiciones de la cache.
//
// Devuelve ok=false si no hay entrada (o si la cache falla): la cache nunca
// debe impedir servir la peticion.
func (s *Service) readRows(ctx context.Context, key string) ([]standings.StandingRow, bool) {
	if s.cache == nil {
		return nil, false
	}
	raw, err := s.cache.Get(ctx, key)
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	var rows []standings.StandingRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		logger.FromContext(ctx).Warn("standings: cache ilegible, se recalcula", "error", err)
		return nil, false
	}
	return rows, true
}

// writeRows guarda la tabla de posiciones en la cache.
func (s *Service) writeRows(ctx context.Context, key string, rows []standings.StandingRow) {
	if s.cache == nil {
		return
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo serializar la tabla", "error", err)
		return
	}
	if err := s.cache.Set(ctx, key, raw, s.cacheTTLSeconds()); err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo cachear la tabla", "error", err)
	}
}

// readPlayers lee las estadisticas de jugadores de la cache.
func (s *Service) readPlayers(ctx context.Context, key string) ([]standings.PlayerStats, bool) {
	if s.cache == nil {
		return nil, false
	}
	raw, err := s.cache.Get(ctx, key)
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	var stats []standings.PlayerStats
	if err := json.Unmarshal(raw, &stats); err != nil {
		logger.FromContext(ctx).Warn("standings: cache de jugadores ilegible", "error", err)
		return nil, false
	}
	return stats, true
}

// writePlayers guarda las estadisticas de jugadores en la cache.
func (s *Service) writePlayers(ctx context.Context, key string, stats []standings.PlayerStats) {
	if s.cache == nil {
		return
	}
	raw, err := json.Marshal(stats)
	if err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo serializar los jugadores", "error", err)
		return
	}
	if err := s.cache.Set(ctx, key, raw, s.cacheTTLSeconds()); err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo cachear los jugadores", "error", err)
	}
}

// readAwards lee el cuadro de honor de la cache.
func (s *Service) readAwards(ctx context.Context, key string) (*AwardsResult, bool) {
	if s.cache == nil {
		return nil, false
	}
	raw, err := s.cache.Get(ctx, key)
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	var result AwardsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		logger.FromContext(ctx).Warn("standings: cache de premios ilegible", "error", err)
		return nil, false
	}
	return &result, true
}

// writeAwards guarda el cuadro de honor en la cache.
func (s *Service) writeAwards(ctx context.Context, key string, result *AwardsResult) {
	if s.cache == nil {
		return
	}
	raw, err := json.Marshal(result)
	if err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo serializar los premios", "error", err)
		return
	}
	if err := s.cache.Set(ctx, key, raw, s.cacheTTLSeconds()); err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo cachear los premios", "error", err)
	}
}

// readPlayerEvents lee el reporte de un jugador de la cache.
func (s *Service) readPlayerEvents(ctx context.Context, key string) (*PlayerEventsResult, bool) {
	if s.cache == nil {
		return nil, false
	}
	raw, err := s.cache.Get(ctx, key)
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	var result PlayerEventsResult
	if err := json.Unmarshal(raw, &result); err != nil {
		logger.FromContext(ctx).Warn("standings: cache de reporte ilegible", "error", err)
		return nil, false
	}
	return &result, true
}

// writePlayerEvents guarda el reporte de un jugador en la cache.
func (s *Service) writePlayerEvents(ctx context.Context, key string, result *PlayerEventsResult) {
	if s.cache == nil {
		return
	}
	raw, err := json.Marshal(result)
	if err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo serializar el reporte", "error", err)
		return
	}
	if err := s.cache.Set(ctx, key, raw, s.cacheTTLSeconds()); err != nil {
		logger.FromContext(ctx).Warn("standings: no se pudo cachear el reporte", "error", err)
	}
}

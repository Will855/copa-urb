package public

import "time"

// ServerTime es la hora autoritativa del servidor.
//
// El frontend la usa para calcular el clock skew del cronometro: si el
// reloj del dispositivo difiere del servidor, corrige sus conteos.
type ServerTime struct {
	ServerTimeUTC time.Time `json:"server_time_utc"`
	UnixMS         int64     `json:"unix_ms"`
}

// GetTime devuelve la hora actual del servidor en UTC.
func (s *Service) GetTime() ServerTime {
	now := s.clock.NowUTC()
	return ServerTime{
		ServerTimeUTC: now,
		UnixMS:        now.UnixMilli(),
	}
}

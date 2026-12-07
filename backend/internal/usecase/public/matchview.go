package public

import (
	"fmt"
	"time"
)

// Constantes del cronometro mostrado en portada.
const (
	// MinutosPorPeriodo es la duracion nominal de un periodo de futsal.
	// Se usa solo para acotar el minuto oficial; la duracion real del
	// torneo se lee de tournaments.half_duration_minutes.
	MinutosPorPeriodo = 15
	// milisegundosPorMinuto convierte el tiempo transcurrido a minutos.
	milisegundosPorMinuto = int64(60_000)
)

// toMatchView convierte un partido en vivo a su vista de portada.
func (s *Service) toMatchView(m LiveMatch, now time.Time) MatchView {
	elapsed := s.elapsedMS(m, now)

	return MatchView{
		MatchID:      m.MatchID,
		TournamentID: m.TournamentID,
		Tournament: TournamentView{
			ID:   m.TournamentID,
			Slug: m.TournamentSlug,
			Name: m.TournamentName,
		},
		HomeTeam:    m.HomeTeam,
		AwayTeam:    m.AwayTeam,
		HomeScore:   m.HomeScore,
		AwayScore:   m.AwayScore,
		Period:      m.ClockPeriod,
		PeriodLabel: PeriodLabel(m.ClockPeriod),
		Clock: ClockView{
			IsRunning: m.ClockIsRunning,
			ElapsedMS: elapsed,
			Display:   FormatClock(elapsed),
			Minute:    OfficialMinute(elapsed, m.ClockPeriod, m.HalfDurationMinutes),
		},
	}
}

// elapsedMS calcula los milisegundos transcurridos en el periodo actual.
//
// El modelo es el del cronometro autoritativo: tiempo acumulado mas el
// delta desde el arranque, si el reloj esta corriendo. Nunca se cuenta
// ticks, se deriva del reloj del servidor.
func (s *Service) elapsedMS(m LiveMatch, now time.Time) int64 {
	elapsed := m.ClockAccumulatedMS
	if m.ClockIsRunning && m.ClockStartedAtUTC != nil {
		delta := now.Sub(*m.ClockStartedAtUTC).Milliseconds()
		if delta > 0 {
			elapsed += delta
		}
	}
	if elapsed < 0 {
		return 0
	}
	return elapsed
}

// FormatClock formatea los milisegundos como mm:ss.
func FormatClock(elapsedMS int64) string {
	if elapsedMS < 0 {
		elapsedMS = 0
	}
	total := elapsedMS / 1000
	minutes := total / 60
	seconds := total % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// OfficialMinute devuelve el minuto oficial del partido dentro del periodo.
func OfficialMinute(elapsedMS int64, period int, halfDurationMinutes int) int {
	if halfDurationMinutes <= 0 {
		halfDurationMinutes = MinutosPorPeriodo
	}
	maxMinute := int64(halfDurationMinutes)
	minute := elapsedMS/milisegundosPorMinuto + 1
	if minute > maxMinute {
		minute = maxMinute
	}
	if minute < 1 {
		minute = 1
	}
	return int(minute)
}

// PeriodLabel devuelve la etiqueta del periodo para el wireframe.
func PeriodLabel(period int) string {
	switch period {
	case 1:
		return "1° Tiempo"
	case 2:
		return "2° Tiempo"
	default:
		return fmt.Sprintf("Periodo %d", period)
	}
}

// toTournamentView convierte un torneo activo a su vista de portada.
func toTournamentView(t ActiveTournament) TournamentView {
	return TournamentView{
		ID:                      t.ID,
		Slug:                    t.Slug,
		Name:                    t.Name,
		Status:                  t.Status,
		StatusLabel:             StatusLabel(t.Status),
		RegisteredTeams:         t.RegisteredTeams,
		MaxTeams:                t.MaxTeams,
		FreeSlots:               t.FreeSlots(),
		RegistrationDeadlineUTC: t.RegistrationDeadlineUTC,
		StartsAtUTC:             t.FirstMatchAtUTC,
	}
}

// StatusLabel traduce el estado del torneo al texto del wireframe.
func StatusLabel(status string) string {
	switch status {
	case "OPEN":
		return "INSCRIPCIONES"
	case "IN_PROGRESS":
		return "EN CURSO"
	case "FINISHED":
		return "FINALIZADO"
	case "DRAFT":
		return "BORRADOR"
	default:
		return status
	}
}

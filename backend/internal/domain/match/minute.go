package match

// MinutePeriodOffset devuelve el offset de minutos del periodo.
//
// El primer periodo empieza en el minuto 1; el segundo continua despues de
// la duracion del primer tiempo (half_duration_minutes del torneo).
func MinutePeriodOffset(period int, halfDurationMinutes int) int {
	if period <= 1 {
		return 0
	}
	return halfDurationMinutes
}

// OfficialMinute calcula el minuto oficial de un evento:
//
//	offset_periodo + floor(elapsed_ms / 60000) + 1
//
// El elapsed_ms es el del periodo en curso (el reloj autoritativo lo aporta).
func OfficialMinute(period int, elapsedMS int64, halfDurationMinutes int) int {
	if elapsedMS < 0 {
		elapsedMS = 0
	}
	return MinutePeriodOffset(period, halfDurationMinutes) + int(elapsedMS/60000) + 1
}

// OfficialMinuteWithRules es OfficialMinute usando las reglas del torneo.
func OfficialMinuteWithRules(period int, elapsedMS int64, rules Rules) int {
	return OfficialMinute(period, elapsedMS, rules.HalfDurationMinutes)
}

package standings

// IsSuspended indica si un jugador queda suspendido.
//
// Regla del torneo: una roja suspende siempre y las amarillas suspenden al
// alcanzar el multiplo del limite configurado (yellow_cards_suspension).
// El limite es un parametro del torneo: nunca una constante del codigo.
//
// Si el limite es 0 o negativo (torneo mal configurado) solo suspende la
// tarjeta roja, para no dividir por cero.
func IsSuspended(yellows, reds, yellowLimit int) bool {
	if reds > 0 {
		return true
	}
	if yellowLimit <= 0 || yellows <= 0 {
		return false
	}
	return yellows%yellowLimit == 0
}

// ApplySuspensions marca los jugadores suspendidos en sus estadisticas.
//
// Se aplica sobre las estadisticas ya calculadas para no repetir la lectura
// de tarjetas.
func ApplySuspensions(stats []PlayerStats, yellowLimit int) {
	for i := range stats {
		stats[i].IsSuspended = IsSuspended(stats[i].YellowCards, stats[i].RedCards, yellowLimit)
	}
}

// ApplyGoalkeeperDefense reparte los goles encajados por el equipo entre sus
// arqueros.
//
// El modelo de datos no guarda quien juego de portero en cada partido, asi
// que el reparto usa los goles en contra del equipo: es la mejor aproximacion
// disponible y la misma que usa el criterio Valla Menos Vencida.
func ApplyGoalkeeperDefense(stats []PlayerStats, teamStats map[string]TeamStats) {
	for i := range stats {
		if !stats[i].IsGoalkeeper {
			continue
		}
		stats[i].GoalsConceded = teamStats[stats[i].TeamID].GoalsAgainst
	}
}

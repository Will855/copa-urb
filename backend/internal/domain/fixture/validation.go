package fixture

// ValidatePair comprueba las reglas de emparejamiento de un partido.
//
// Reglas:
//   - el equipo local y el visitante deben ser distintos;
//   - ambos equipos deben pertenecer al torneo del partido.
//
// homeTournamentID y awayTournamentID son el torneo al que pertenece cada
// equipo segun la base de datos.
func ValidatePair(tournamentID string, homeTeamID, awayTeamID string, homeTournamentID, awayTournamentID string) error {
	if homeTeamID == awayTeamID {
		return ErrSameTeam
	}
	if homeTournamentID != tournamentID {
		return ErrTeamNotInTournament
	}
	if awayTournamentID != tournamentID {
		return ErrTeamNotInTournament
	}
	return nil
}

// ValidateScores comprueba que el marcador no tenga valores negativos.
func ValidateScores(homeScore, awayScore int) error {
	if homeScore < 0 || awayScore < 0 {
		return ErrInvalidScore
	}
	return nil
}

// ValidateNoDuplicatePair comprueba que el par no exista ya en la fase.
//
// existing son los pares ya registrados en esa fase (se comparan de forma
// insensible al orden local/visitante).
func ValidateNoDuplicatePair(existing []Pair, candidate Pair) error {
	key := candidate.Key()
	for _, p := range existing {
		if p.Key() == key {
			return ErrDuplicatePair
		}
	}
	return nil
}

// ValidatePhase comprueba que la fase tenga un valor utilizable.
// La fase vacia se interpreta como fase regular.
func ValidatePhase(phase string) error {
	if phase == "" {
		return nil
	}
	switch phase {
	case PhaseRegular, PhaseKnockout:
		return nil
	default:
		return ErrInvalidPhase
	}
}

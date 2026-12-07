// Package standings contiene el motor de calculo puro de la tabla de
// posiciones, las suspensiones y el cuadro de honor.
//
// El motor NO tiene estado, NO hace I/O y NO importa infraestructura: recibe
// los datos crudos del torneo (partidos, eventos, plantilla) y devuelve el
// resultado deterministico. Toda la configuracion (criterios de desempate,
// limite de amarillas para suspension) llega por parametro: nada se quema en
// codigo.
package standings

// Tipos de evento de mesa que alimentan las estadisticas.
const (
	EventGoal   = "GOAL"
	EventYellow = "YELLOW"
	EventRed    = "RED"
)

// Estados de partido que cuentan para la tabla. Un partido SCHEDULED
// todavia no ha disputado y por tanto no genera PJ ni resultado.
const (
	StatusLive     = "LIVE"
	StatusFinished = "FINISHED"
)

// Criterios de desempate soportados por el motor. El orden real lo decide
// la configuracion del torneo (tournaments.tiebreakers).
const (
	TiebreakerGoalDiff   = "GOAL_DIFF"
	TiebreakerGoalsFor   = "GOALS_FOR"
	TiebreakerHeadToHead = "HEAD_TO_HEAD"
	TiebreakerFairPlay   = "FAIR_PLAY"
)

// Puntos por resultado.
const (
	PointsWin  = 3
	PointsDraw = 1
	PointsLoss = 0
)

// Puntos de fair play por tarjeta (se usan para el desempate FAIR_PLAY).
const (
	FairPlayYellow = 1
	FairPlayRed    = 3
)

// Tipos de premio del cuadro de honor.
const (
	AwardPichichi          = "PICHICHI"
	AwardVallaMenosVencida = "VALLA_MENOS_VENCIDA"
	AwardMVPTorneo         = "MVP_TORNEO"
)

package standings

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func reporteDePrueba() ([]TeamInput, []MatchInput, []PlayerEvent) {
	base := time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)
	voided := base.Add(30 * time.Minute)

	teams := []TeamInput{
		{ID: "a", Name: "Alfa"},
		{ID: "b", Name: "Bravo"},
	}
	played := []MatchInput{
		{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 2, AwayScore: 1, Status: StatusFinished, ScheduledAt: base, MVPPlayerID: "p2"},
		{ID: "m2", HomeTeamID: "b", AwayTeamID: "a", HomeScore: 0, AwayScore: 0, Status: StatusFinished, ScheduledAt: base.Add(48 * time.Hour)},
		{ID: "m3", HomeTeamID: "a", AwayTeamID: "b", HomeScore: 1, AwayScore: 1, Status: StatusLive, ScheduledAt: base.Add(96 * time.Hour)},
	}
	events := []PlayerEvent{
		{ID: "e1", MatchID: "m1", PlayerID: "p2", Type: EventGoal, Period: 1, MatchMinute: 3},
		{ID: "e2", MatchID: "m1", PlayerID: "p2", Type: EventGoal, Period: 2, MatchMinute: 12},
		{ID: "e3", MatchID: "m1", PlayerID: "p3", Type: EventYellow, Period: 1, MatchMinute: 5},
		{ID: "e4", MatchID: "m1", PlayerID: "p2", Type: EventYellow, Period: 2, MatchMinute: 14, VoidedAtUTC: &voided},
		{ID: "e5", MatchID: "m3", PlayerID: "p2", Type: EventRed, Period: 1, MatchMinute: 8},
	}
	return teams, played, events
}

func TestBuildPlayerReportAgrupaPorPartido(t *testing.T) {
	teams, played, events := reporteDePrueba()

	report := BuildPlayerReport("p2", teams, played, events)

	require.Len(t, report, 2, "solo entran los partidos con algo que reportar")
	require.Equal(t, "m3", report[0].MatchID, "el partido mas reciente va primero")
	require.Equal(t, "m1", report[1].MatchID)
}

func TestBuildPlayerReportResuelveNombresYMarcador(t *testing.T) {
	teams, played, events := reporteDePrueba()

	report := BuildPlayerReport("p2", teams, played, events)
	m1 := report[1]

	require.Equal(t, "Alfa", m1.HomeTeamName)
	require.Equal(t, "Bravo", m1.AwayTeamName)
	require.Equal(t, 2, m1.HomeScore)
	require.Equal(t, 1, m1.AwayScore)
	require.True(t, m1.IsMVP)
	require.Equal(t, StatusFinished, m1.Status)
}

func TestBuildPlayerReportConservaEventosAnulados(t *testing.T) {
	teams, played, events := reporteDePrueba()

	report := BuildPlayerReport("p2", teams, played, events)
	m1 := report[1]

	require.Len(t, m1.Events, 3, "el evento anulado no se oculta: deja rastro")
	require.NotNil(t, m1.Events[2].VoidedAtUTC)
	require.Equal(t, EventYellow, m1.Events[2].Type)
}

func TestBuildPlayerReportIgnoraEventosDeOtrosJugadores(t *testing.T) {
	teams, played, events := reporteDePrueba()

	report := BuildPlayerReport("p3", teams, played, events)

	require.Len(t, report, 1)
	require.Equal(t, "m1", report[0].MatchID)
	require.Len(t, report[0].Events, 1)
	require.False(t, report[0].IsMVP)
}

func TestBuildPlayerReportIncluyeMVPSinEventos(t *testing.T) {
	teams := []TeamInput{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Bravo"}}
	played := []MatchInput{{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", Status: StatusFinished, MVPPlayerID: "p9"}}

	report := BuildPlayerReport("p9", teams, played, nil)

	require.Len(t, report, 1)
	require.True(t, report[0].IsMVP)
	require.Empty(t, report[0].Events)
}

func TestBuildPlayerReportSinNadaQueReportar(t *testing.T) {
	teams, played, events := reporteDePrueba()

	report := BuildPlayerReport("p99", teams, played, events)

	require.NotNil(t, report, "la respuesta debe ser [] y no null")
	require.Empty(t, report)
}

func TestBuildPlayerReportSinJugador(t *testing.T) {
	teams, played, events := reporteDePrueba()

	require.Empty(t, BuildPlayerReport("", teams, played, events))
}

func TestBuildPlayerReportOrdenaEventosComoLlegan(t *testing.T) {
	teams := []TeamInput{{ID: "a", Name: "Alfa"}, {ID: "b", Name: "Bravo"}}
	played := []MatchInput{{ID: "m1", HomeTeamID: "a", AwayTeamID: "b", Status: StatusFinished}}
	events := []PlayerEvent{
		{ID: "e1", MatchID: "m1", PlayerID: "p1", Type: EventGoal, Period: 1, MatchMinute: 2},
		{ID: "e2", MatchID: "m1", PlayerID: "p1", Type: EventYellow, Period: 2, MatchMinute: 9},
		{ID: "e3", MatchID: "m1", PlayerID: "p1", Type: EventGoal, Period: 2, MatchMinute: 14},
	}

	report := BuildPlayerReport("p1", teams, played, events)

	require.Equal(t, []string{"e1", "e2", "e3"}, []string{
		report[0].Events[0].ID,
		report[0].Events[1].ID,
		report[0].Events[2].ID,
	})
}

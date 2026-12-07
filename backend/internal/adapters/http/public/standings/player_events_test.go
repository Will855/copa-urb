package standings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/standings"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

func TestHandlerPlayerEvents(t *testing.T) {
	voided := time.Date(2026, 12, 4, 21, 40, 0, 0, time.UTC)
	svc := &fakeService{
		playerEvents: &usecase.PlayerEventsResult{
			PlayerID: "p2",
			Matches: []domain.PlayerMatchReport{
				{
					MatchID:      "m1",
					ScheduledAt:  time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC),
					Status:       domain.StatusFinished,
					HomeTeamID:   "a",
					HomeTeamName: "Alfa",
					AwayTeamID:   "b",
					AwayTeamName: "Bravo",
					HomeScore:    2,
					AwayScore:    1,
					IsMVP:        true,
					Events: []domain.PlayerEvent{
						{ID: "e1", Type: domain.EventGoal, Period: 1, MatchMinute: 4},
						{ID: "e2", Type: domain.EventYellow, Period: 2, MatchMinute: 11, VoidedAtUTC: &voided},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/copa-urb/players/p2/events", nil)
	rec := httptest.NewRecorder()
	nuevoRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, CacheControl, rec.Header().Get("Cache-Control"))
	require.Equal(t, "p2", svc.lastPlayerID)

	var body struct {
		Data struct {
			PlayerID string `json:"playerId"`
			Matches  []struct {
				MatchID   string                    `json:"matchId"`
				Status    string                    `json:"status"`
				HomeTeam  struct{ ID, Name string } `json:"homeTeam"`
				AwayTeam  struct{ ID, Name string } `json:"awayTeam"`
				HomeScore int                       `json:"homeScore"`
				AwayScore int                       `json:"awayScore"`
				IsMVP     bool                      `json:"isMvp"`
				Events    []struct {
					ID          string  `json:"id"`
					EventType   string  `json:"eventType"`
					Period      int     `json:"period"`
					MatchMinute int     `json:"matchMinute"`
					VoidedAtUTC *string `json:"voidedAtUtc"`
				} `json:"events"`
			} `json:"matches"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	require.Equal(t, "p2", body.Data.PlayerID)
	require.Len(t, body.Data.Matches, 1)

	m := body.Data.Matches[0]
	require.Equal(t, "m1", m.MatchID)
	require.Equal(t, domain.StatusFinished, m.Status)
	require.Equal(t, "Alfa", m.HomeTeam.Name)
	require.Equal(t, "Bravo", m.AwayTeam.Name)
	require.Equal(t, 2, m.HomeScore)
	require.Equal(t, 1, m.AwayScore)
	require.True(t, m.IsMVP)

	require.Len(t, m.Events, 2)
	require.Equal(t, domain.EventGoal, m.Events[0].EventType)
	require.Equal(t, 4, m.Events[0].MatchMinute)
	require.Nil(t, m.Events[0].VoidedAtUTC)
	require.NotNil(t, m.Events[1].VoidedAtUTC, "el evento anulado viaja con su marca")
}

func TestHandlerPlayerEventsPropagaElError(t *testing.T) {
	svc := &fakeService{playerEventsE: contract.NotFound("jugador no encontrado en el torneo")}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/copa-urb/players/p99/events", nil)
	rec := httptest.NewRecorder()
	nuevoRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, contract.ErrNotFound, body.Error.Code)
}

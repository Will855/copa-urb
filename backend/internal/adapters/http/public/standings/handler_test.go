package standings

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/standings"
	usecase "github.com/copaurb/futsalpro/backend/internal/usecase/standings"
)

// fakeService es un caso de uso en memoria para las pruebas del handler.
type fakeService struct {
	standings     *usecase.StandingsResult
	players       *usecase.PlayersResult
	awards        *usecase.AwardsResult
	playerEvents  *usecase.PlayerEventsResult
	playerEventsE error
	lastQuery     usecase.PlayersQuery
	lastPlayerID  string
}

func (f *fakeService) GetStandings(ctx context.Context, slug string) (*usecase.StandingsResult, error) {
	return f.standings, nil
}

func (f *fakeService) GetPlayers(ctx context.Context, slug string, q usecase.PlayersQuery) (*usecase.PlayersResult, error) {
	f.lastQuery = q
	return f.players, nil
}

func (f *fakeService) GetAwards(ctx context.Context, slug string) (*usecase.AwardsResult, error) {
	return f.awards, nil
}

func (f *fakeService) GetPlayerEvents(ctx context.Context, slug, playerID string) (*usecase.PlayerEventsResult, error) {
	f.lastPlayerID = playerID
	return f.playerEvents, f.playerEventsE
}

// nuevoRouter monta el handler en un router de pruebas.
func nuevoRouter(svc Service) chi.Router {
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(Deps{Service: svc}))
	return r
}

func TestHandlerStandings(t *testing.T) {
	svc := &fakeService{
		standings: &usecase.StandingsResult{
			TournamentID:   "tor-1",
			TournamentName: "Copa Urb",
			Tiebreakers:    []string{domain.TiebreakerGoalDiff},
			Rows: []domain.StandingRow{
				{
					Position: 1,
					TeamID:   "a",
					TeamName: "Alfa",
					Stats:    domain.TeamStats{Played: 2, Won: 2, GoalsFor: 5, GoalsAgainst: 1, GoalDiff: 4, Points: 6},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/copa-urb/standings", nil)
	rec := httptest.NewRecorder()
	nuevoRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, CacheControl, rec.Header().Get("Cache-Control"))

	var body struct {
		Data struct {
			TournamentName string `json:"tournamentName"`
			Rows           []struct {
				Position int    `json:"position"`
				TeamName string `json:"teamName"`
				GoalDiff int    `json:"goalDiff"`
			} `json:"rows"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, "Copa Urb", body.Data.TournamentName)
	require.Len(t, body.Data.Rows, 1)
	require.Equal(t, "Alfa", body.Data.Rows[0].TeamName)
	require.Equal(t, 4, body.Data.Rows[0].GoalDiff)
}

func TestHandlerPlayersLeeLosFiltros(t *testing.T) {
	svc := &fakeService{
		players: &usecase.PlayersResult{
			Players: []domain.PlayerStats{
				{PlayerID: "p1", FullName: "Ana", TeamID: "a", Goals: 2, IsSuspended: true},
			},
			Total:  1,
			Limit:  10,
			Offset: 0,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/copa-urb/players?teamId=a&q=an&limit=10&offset=0", nil)
	rec := httptest.NewRecorder()
	nuevoRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "a", svc.lastQuery.TeamID)
	require.Equal(t, "an", svc.lastQuery.Q)
	require.Equal(t, 10, svc.lastQuery.Limit)

	var body struct {
		Data struct {
			Players []struct {
				PlayerID    string `json:"playerId"`
				IsSuspended bool   `json:"isSuspended"`
			} `json:"players"`
		} `json:"data"`
		Meta struct {
			Page struct {
				Total int `json:"total"`
			} `json:"page"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data.Players, 1)
	require.True(t, body.Data.Players[0].IsSuspended)
	require.Equal(t, 1, body.Meta.Page.Total)
}

func TestHandlerAwards(t *testing.T) {
	svc := &fakeService{
		awards: &usecase.AwardsResult{
			Pichichi: []domain.Award{
				{Type: domain.AwardPichichi, Rank: 1, PlayerID: "p2", PlayerName: "Beto", Value: 7, Detail: "7 goles"},
			},
			VallaMenosVencida: []domain.Award{},
			MVPTorneo:         []domain.Award{},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/copa-urb/awards", nil)
	rec := httptest.NewRecorder()
	nuevoRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, CacheControl, rec.Header().Get("Cache-Control"))

	var body struct {
		Data struct {
			Pichichi []struct {
				PlayerName string `json:"playerName"`
				Value      int    `json:"value"`
			} `json:"pichichi"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data.Pichichi, 1)
	require.Equal(t, "Beto", body.Data.Pichichi[0].PlayerName)
}

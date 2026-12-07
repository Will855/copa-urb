package mesa

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/domain/match"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/mesa"
)

const (
	testMatchID = "11111111-1111-1111-1111-111111111111"
	testHomeID  = "22222222-2222-2222-2222-222222222222"
	testAwayID  = "33333333-3333-3333-3333-333333333333"
)

// stubService es un doble del caso de uso para probar el adaptador HTTP.
type stubService struct {
	claimedRole contract.OperatorRole
	claimedBy   string
	lastCommand mesa.Command
	lastSync    []mesa.SyncMutation
	syncResults []mesa.SyncResult
	clockErr    error
}

func (s *stubService) Claim(_ context.Context, _ string, role contract.OperatorRole, deviceID string) (*match.Match, error) {
	s.claimedRole = role
	s.claimedBy = deviceID
	return testMatch(), nil
}

func (s *stubService) Clock(_ context.Context, cmd mesa.Command) (*mesa.CommandResult, error) {
	s.lastCommand = cmd
	if s.clockErr != nil {
		return nil, s.clockErr
	}
	return &mesa.CommandResult{
		Match:          testMatch(),
		MutationStatus: mesa.MutationApplied,
		StateVersion:   7,
	}, nil
}

func (s *stubService) AddEvent(_ context.Context, cmd mesa.Command) (*mesa.CommandResult, error) {
	s.lastCommand = cmd
	return &mesa.CommandResult{Match: testMatch(), MutationStatus: mesa.MutationApplied, StateVersion: 8}, nil
}

func (s *stubService) Undo(_ context.Context, cmd mesa.Command) (*mesa.CommandResult, error) {
	s.lastCommand = cmd
	return &mesa.CommandResult{Match: testMatch(), MutationStatus: mesa.MutationApplied, StateVersion: 9}, nil
}

func (s *stubService) Sync(_ context.Context, _ string, mutations []mesa.SyncMutation) ([]mesa.SyncResult, error) {
	s.lastSync = mutations
	return s.syncResults, nil
}

func (s *stubService) Now() time.Time {
	return time.Date(2026, 3, 14, 18, 0, 0, 0, time.UTC)
}

func testMatch() *match.Match {
	return &match.Match{
		ID:           testMatchID,
		TournamentID: "tor-1",
		Status:       match.StatusLive,
		HomeTeamID:   testHomeID,
		AwayTeamID:   testAwayID,
		HomeScore:    2,
		AwayScore:    1,
		Clock:        match.ClockState{Period: 1, AccumulatedMS: 12000},
		StateVersion: 7,
	}
}

// newTestRouter monta las rutas con un principal de arbitro.
func newTestRouter(stub *stubService) chi.Router {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := ports.WithPrincipal(req.Context(), contract.Principal{
				UserID: "arbitro-1",
				Role:   contract.RoleReferee,
			})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	RegisterRoutes(r, NewHandler(Deps{Service: stub}))
	return r
}

// doRequest envia una peticion al router de pruebas.
func doRequest(r chi.Router, method, path string, body any, deviceID string) *httptest.ResponseRecorder {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if deviceID != "" {
		req.Header.Set("X-Device-ID", deviceID)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestReclamarRolDevuelveElDispositivo(t *testing.T) {
	stub := &stubService{}
	r := newTestRouter(stub)

	rec := doRequest(r, http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/claim",
		map[string]any{"operatorRole": "EVENTS"}, "tablet-2")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, contract.OperatorEvents, stub.claimedRole)
	require.Equal(t, "tablet-2", stub.claimedBy)

	var env struct {
		Data ClaimResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.Equal(t, "EVENTS", env.Data.OperatorRole)
	require.Equal(t, "tablet-2", env.Data.DeviceID)
	require.Equal(t, 2, env.Data.Match.HomeScore)
	require.Equal(t, int64(7), env.Data.Match.StateVersion)
}

func TestSinDeviceIDLaPeticionSeRechaza(t *testing.T) {
	stub := &stubService{}
	r := newTestRouter(stub)

	rec := doRequest(r, http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/claim",
		map[string]any{"operatorRole": "CLOCK"}, "")
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestElClientMutationIDEsObligatorio(t *testing.T) {
	stub := &stubService{}
	r := newTestRouter(stub)

	rec := doRequest(r, http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/clock",
		map[string]any{"command": "START", "operatorRole": "CLOCK"}, "tablet-1")
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestComandoDeRelojViajaAlCasoDeUso(t *testing.T) {
	stub := &stubService{}
	r := newTestRouter(stub)

	rec := doRequest(r, http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/clock", map[string]any{
		"command":            "START",
		"clientMutationId":   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"operatorRole":       "CLOCK",
		"clientOccurredAtMs": 1700000000000,
	}, "tablet-1")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, match.CommandStart, stub.lastCommand.Kind)
	require.Equal(t, "tablet-1", stub.lastCommand.DeviceID)
	require.Equal(t, contract.OperatorClock, stub.lastCommand.OperatorRole)
	require.Equal(t, int64(1700000000000), stub.lastCommand.ClientOccurredAtMS)

	var env struct {
		Data CommandResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.True(t, env.Data.Applied)
	require.Equal(t, int64(7), env.Data.StateVersion)
}

func TestSyncDevuelveElResultadoPorMutacion(t *testing.T) {
	stub := &stubService{
		syncResults: []mesa.SyncResult{
			{ClientMutationID: "m-1", Status: mesa.MutationApplied, StateVersion: 8},
			{ClientMutationID: "m-2", Status: mesa.MutationRejectedMatchFinished, StateVersion: 8},
		},
	}
	r := newTestRouter(stub)

	rec := doRequest(r, http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/sync", map[string]any{
		"mutations": []map[string]any{
			{
				"clientMutationId":   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
				"command":            "GOAL",
				"operatorRole":       "EVENTS",
				"teamId":             testHomeID,
				"clientOccurredAtMs": 100,
			},
		},
	}, "tablet-2")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, stub.lastSync, 1)
	require.Equal(t, "tablet-2", stub.lastSync[0].DeviceID)
	require.Equal(t, match.CommandGoal, stub.lastSync[0].Kind)

	var env struct {
		Data SyncResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.Len(t, env.Data.Results, 2)
	require.Equal(t, "APPLIED", env.Data.Results[0].Status)
	require.Equal(t, "REJECTED_MATCH_FINISHED", env.Data.Results[1].Status)
	require.Equal(t, int64(8), env.Data.Results[1].StateVersion)
}

func TestSinRolDeArbitroNoSePuedeOperar(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(Deps{Service: &stubService{}}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/mesa/matches/"+testMatchID+"/claim",
		bytes.NewReader([]byte(`{"operatorRole":"CLOCK"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-ID", "tablet-1")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

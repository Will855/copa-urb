package fixture

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/fixture"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubService es un doble de test del caso de uso.
type stubService struct {
	matches []domain.Match
	detail  domain.MatchDetail
	err     error

	lastOverride uc.OverrideCommand
	lastActor    string
}

func (s *stubService) CreateMatch(ctx context.Context, cmd uc.CreateMatchCommand) (domain.Match, error) {
	if s.err != nil {
		return domain.Match{}, s.err
	}
	return domain.Match{ID: "m1", TournamentID: cmd.TournamentID, Status: domain.StatusScheduled}, nil
}

func (s *stubService) GenerateRoundRobin(ctx context.Context, cmd uc.RoundRobinCommand) (uc.RoundRobinResult, error) {
	if s.err != nil {
		return uc.RoundRobinResult{}, s.err
	}
	return uc.RoundRobinResult{Phase: domain.PhaseRegular, Created: 6, MatchIDs: []string{"m1", "m2"}}, nil
}

func (s *stubService) OverrideMatch(ctx context.Context, matchID string, cmd uc.OverrideCommand, actorID string) (domain.Match, error) {
	s.lastOverride = cmd
	s.lastActor = actorID
	if s.err != nil {
		return domain.Match{}, s.err
	}
	return domain.Match{ID: matchID, Status: domain.StatusFinished, StateVersion: 9}, nil
}

func (s *stubService) ListMatches(ctx context.Context, q uc.MatchQuery) ([]domain.Match, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.matches, nil
}

func (s *stubService) GetMatchDetail(ctx context.Context, matchID string) (domain.MatchDetail, error) {
	if s.err != nil {
		return domain.MatchDetail{}, s.err
	}
	return s.detail, nil
}

// newTestRouter monta el handler sobre un router chi con contexto de admin.
func newTestRouter(svc MatchService) http.Handler {
	r := chi.NewRouter()
	h := NewHandler(Deps{Service: svc})
	RegisterRoutes(r, h)
	return r
}

// TestListMatchesRespuestaCamelCase verifica el envelope y el camelCase.
func TestListMatchesRespuestaCamelCase(t *testing.T) {
	svc := &stubService{matches: []domain.Match{{
		ID:             "m1",
		TournamentID:   "tor1",
		Phase:          domain.PhaseRegular,
		ScheduledAtUTC: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC),
		Status:         domain.StatusScheduled,
		HomeTeamID:     "t1",
		AwayTeamID:     "t2",
		StateVersion:   1,
	}}}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/tor1/matches", nil)
	req = req.WithContext(ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "admin-1",
		Role:   contract.RoleAdmin,
	}))
	rec := httptest.NewRecorder()

	newTestRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, `"homeTeamId"`)
	assert.Contains(t, body, `"scheduledAtUtc"`)
	assert.Contains(t, body, `"stateVersion"`)
}

// TestListMatchesSinPermiso verifica que un usuario no ADMIN recibe 403.
func TestListMatchesSinPermiso(t *testing.T) {
	svc := &stubService{}

	req := httptest.NewRequest(http.MethodGet, "/tournaments/tor1/matches", nil)
	req = req.WithContext(ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "cap-1",
		Role:   contract.RoleCaptain,
	}))
	rec := httptest.NewRecorder()

	newTestRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

// TestOverrideMatchPropagaActorYComando verifica el mapeo del request.
func TestOverrideMatchPropagaActorYComando(t *testing.T) {
	svc := &stubService{}

	payload := `{"homeScore":4,"awayScore":1,"status":"FINISHED","reason":"correccion"}`
	req := httptest.NewRequest(http.MethodPatch, "/matches/m1/override", strings.NewReader(payload))
	req = req.WithContext(ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "admin-9",
		Role:   contract.RoleAdmin,
	}))
	rec := httptest.NewRecorder()

	newTestRouter(svc).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "admin-9", svc.lastActor)
	require.NotNil(t, svc.lastOverride.HomeScore)
	assert.Equal(t, 4, *svc.lastOverride.HomeScore)
	require.NotNil(t, svc.lastOverride.Status)
	assert.Equal(t, domain.StatusFinished, *svc.lastOverride.Status)
	assert.Equal(t, "correccion", svc.lastOverride.Reason)
}

// TestCreateMatchCuerpoInvalido verifica el error de validacion del body.
func TestCreateMatchCuerpoInvalido(t *testing.T) {
	svc := &stubService{}

	req := httptest.NewRequest(http.MethodPost, "/tournaments/tor1/matches",
		strings.NewReader(`{"homeTeamId":"t1","unknownField":1}`))
	req = req.WithContext(ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "admin-1",
		Role:   contract.RoleAdmin,
	}))
	rec := httptest.NewRecorder()

	newTestRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var env contract.Envelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.NotNil(t, env.Error)
	assert.Equal(t, contract.ErrValidation, env.Error.Code)
}

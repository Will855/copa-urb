package captain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/usecase/captain"
)

// stubService permite probar el handler sin tocar la base de datos.
//
// Implementa las operaciones que el handler necesita mediante un servicio
// real, pero con un repositorio en memoria.
type stubRepo struct {
	invitations map[string]domain.Invitation
	teams       map[string]domain.Team
}

func newStubRepo() *stubRepo {
	return &stubRepo{invitations: map[string]domain.Invitation{}, teams: map[string]domain.Team{}}
}

func (s *stubRepo) LockInvitationByToken(_ context.Context, token string) (domain.Invitation, error) {
	inv, ok := s.invitations[token]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return inv, nil
}
func (s *stubRepo) MarkInvitationRedeemed(_ context.Context, id string, at time.Time) error {
	return nil
}
func (s *stubRepo) CountTeams(_ context.Context, _ string) (int, error) { return 0, nil }
func (s *stubRepo) InsertTeam(_ context.Context, t domain.Team) (domain.Team, error) {
	s.teams[t.ID] = t
	return t, nil
}
func (s *stubRepo) InsertPlayer(_ context.Context, p domain.Player) (domain.Player, error) {
	return p, nil
}
func (s *stubRepo) FindTeamByAccessCode(_ context.Context, _ string) (domain.Team, error) {
	return domain.Team{}, domain.ErrNotFound
}
func (s *stubRepo) FindTeamByID(_ context.Context, id string) (domain.Team, error) {
	t, ok := s.teams[id]
	if !ok {
		return domain.Team{}, domain.ErrNotFound
	}
	return t, nil
}
func (s *stubRepo) FindTeamByInvitationToken(_ context.Context, _ string) (domain.Team, error) {
	return domain.Team{}, domain.ErrNotFound
}
func (s *stubRepo) ListPlayers(_ context.Context, _ string) ([]domain.Player, error) {
	return nil, nil
}
func (s *stubRepo) CountPlayers(_ context.Context, _ string) (int, error) { return 0, nil }
func (s *stubRepo) FindPlayerByID(_ context.Context, _ string) (domain.Player, error) {
	return domain.Player{}, domain.ErrNotFound
}
func (s *stubRepo) UpdatePlayer(_ context.Context, _ domain.Player) error { return nil }
func (s *stubRepo) DeletePlayer(_ context.Context, _ string) error        { return nil }
func (s *stubRepo) ClearCaptain(_ context.Context, _ string) error        { return nil }

// stubRules entrega reglas fijas.
type stubRules struct{ rules captain.Rules }

func (s *stubRules) GetRules(_ context.Context, _ string) (captain.Rules, error) {
	return s.rules, nil
}

// stubIssuer emite un token ficticio.
type stubIssuer struct{}

func (stubIssuer) IssueCaptainToken(_ context.Context, _, _ string) (string, error) {
	return "jwt", nil
}

// stubHasher hashea de forma trivial.
type stubHasher struct{}

func (stubHasher) Hash(v string) (string, error) { return "h:" + v, nil }
func (stubHasher) Verify(h, v string) bool       { return h == "h:"+v }

// stubTxManager no abre transaccion real.
type stubTxManager struct{}

func (stubTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// newTestHandler arma un handler con dependencias en memoria.
func newTestHandler() (*Handler, *stubRepo) {
	repo := newStubRepo()
	clk := clock.NewFake(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))
	svc := captain.NewService(repo,
		&stubRules{rules: captain.Rules{MaxTeams: 8, MaxPlayers: 12, MinPlayers: 5, RegistrationDeadlineUTC: clk.NowUTC().Add(24 * time.Hour)}},
		stubIssuer{}, stubHasher{}, stubTxManager{}, idgen.New(), clk, domainauth.DefaultPINLength)
	return NewHandler(Deps{CaptainService: svc}), repo
}

func TestRedeemEndpoint_ReturnsCreated(t *testing.T) {
	h, repo := newTestHandler()
	repo.invitations["INV-BOSQUE-1A2B3C4D"] = domain.Invitation{
		ID: "inv-1", TournamentID: "t1", Token: "INV-BOSQUE-1A2B3C4D", Status: domain.InvitationAvailable,
	}

	body := `{"token":"INV-BOSQUE-1A2B3C4D","teamName":"Bosques FC","urbanization":"Bosques","colorHex":"#10b981","captainName":"Ana","captainPin":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/redeem", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.RedeemInvitation(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var env contract.Envelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Nil(t, env.Error)
}

func TestRedeemEndpoint_InvalidPayload(t *testing.T) {
	h, _ := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/redeem", strings.NewReader(`{"token":`))
	rec := httptest.NewRecorder()

	h.RedeemInvitation(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestRedeemEndpoint_ValidationError(t *testing.T) {
	h, _ := newTestHandler()

	body := `{"token":"malo","teamName":"B","urbanization":"B","colorHex":"#10b981","captainName":"A","captainPin":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/redeem", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.RedeemInvitation(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCaptainRoutes_RequireRole(t *testing.T) {
	h, _ := newTestHandler()

	r := chi.NewRouter()
	RegisterRoutes(r, h)

	// Sin principal en contexto, el grupo protegido responde 401.
	req := httptest.NewRequest(http.MethodGet, "/captain/team", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestCaptainRoutes_RegisteredPaths(t *testing.T) {
	h, _ := newTestHandler()

	r := chi.NewRouter()
	RegisterRoutes(r, h)

	// Las rutas registradas responden (no 404) para metodos validos.
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/invitations/redeem"},
		{http.MethodPost, "/auth/captain/login"},
		{http.MethodGet, "/captain/team"},
		{http.MethodPost, "/captain/players"},
		{http.MethodPatch, "/captain/players/abc"},
		{http.MethodDelete, "/captain/players/abc"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.NotEqual(t, http.StatusNotFound, rec.Code, tc.path)
	}
}

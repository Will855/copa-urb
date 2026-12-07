package tournament

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// nuevoRouter construye el router con las rutas de admin y las publicas,
// compartiendo el mismo servicio (y por tanto el mismo repositorio fake).
func nuevoRouter(t *testing.T) chi.Router {
	t.Helper()

	svc := uc.New(uc.Deps{
		Repo:  newRepoFake(),
		Clock: clockFake(),
	})

	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(Deps{Service: svc}))
	RegisterPublicRoutes(r, NewHandler(Deps{Service: svc}))
	return r
}

// do ejecuta una peticion como administrador autenticado.
func do(r chi.Router, method, path string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	ctx := ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "admin-1",
		Role:   contract.RoleAdmin,
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req.WithContext(ctx))
	return rec
}

// envelope generico para leer las respuestas.
type envelope[T any] struct {
	Data  T                  `json:"data"`
	Error *contract.AppError `json:"error"`
}

// cuerpoAlta es el cuerpo estandar de alta de un torneo.
func cuerpoAlta() map[string]any {
	return map[string]any{
		"slug":                    "copa-2026",
		"name":                    "Copa 2026",
		"registrationDeadlineUtc": "2026-03-01T12:00:00Z",
	}
}

func TestCreateTournament(t *testing.T) {
	t.Parallel()

	rec := do(nuevoRouter(t), http.MethodPost, "/tournaments", cuerpoAlta())
	require.Equal(t, http.StatusCreated, rec.Code)

	var env envelope[TournamentResponse]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Equal(t, "copa-2026", env.Data.Slug)
	assert.Equal(t, "DRAFT", env.Data.Status)
	assert.Equal(t, 8, env.Data.MaxTeams)
	assert.Equal(t, 12, env.Data.MaxPlayers)
	assert.Equal(t, "2026-03-01T12:00:00Z", env.Data.RegistrationDeadlineUTC)
	assert.Equal(t, []string{"GOAL_DIFF", "GOALS_FOR", "HEAD_TO_HEAD", "FAIR_PLAY"}, env.Data.Tiebreakers)
	assert.Equal(t, "STOPPAGE", env.Data.ClockType)
}

func TestCreateTournamentConReglasInvalidas(t *testing.T) {
	t.Parallel()

	body := cuerpoAlta()
	body["maxTeams"] = 1

	rec := do(nuevoRouter(t), http.MethodPost, "/tournaments", body)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	var env envelope[TournamentResponse]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.NotNil(t, env.Error)
	assert.Equal(t, contract.ErrValidation, env.Error.Code)
}

func TestCreateTournamentConCampoDesconocido(t *testing.T) {
	t.Parallel()

	body := cuerpoAlta()
	body["maxTeamz"] = 12

	rec := do(nuevoRouter(t), http.MethodPost, "/tournaments", body)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateTournamentConSlugDuplicado(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)
	require.Equal(t, http.StatusConflict, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)
}

func TestCreateTournamentConFechaInvalida(t *testing.T) {
	t.Parallel()

	body := cuerpoAlta()
	body["registrationDeadlineUtc"] = "no-es-una-fecha"

	rec := do(nuevoRouter(t), http.MethodPost, "/tournaments", body)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateConfigTorneo(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodPatch, "/tournaments/11111111-1111-1111-1111-111111111111/config", map[string]any{
		"halfDurationMinutes": 20,
	})
	require.Equal(t, http.StatusOK, rec.Code)

	var env envelope[TournamentResponse]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Equal(t, 20, env.Data.HalfDurationMinutes)
	// Los campos no enviados no cambian.
	assert.Equal(t, 8, env.Data.MaxTeams)
}

func TestUpdateConfigSinCampos(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodPatch, "/tournaments/11111111-1111-1111-1111-111111111111/config", map[string]any{})
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateConfigTorneoInexistente(t *testing.T) {
	t.Parallel()

	rec := do(nuevoRouter(t), http.MethodPatch, "/tournaments/no-existe/config", map[string]any{
		"halfDurationMinutes": 20,
	})
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUpdateConfigConTiebreakersInvalidos(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodPatch, "/tournaments/11111111-1111-1111-1111-111111111111/config", map[string]any{
		"tiebreakers": []string{"NOPE"},
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestListTournaments(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodGet, "/tournaments", nil)
	require.Equal(t, http.StatusOK, rec.Code)

	var env envelope[ListTournamentsResponse]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Equal(t, 1, env.Data.Total)
	require.Len(t, env.Data.Items, 1)
	assert.Equal(t, "copa-2026", env.Data.Items[0].Slug)
}

func TestListTournamentsConFiltroDeEstadoInvalido(t *testing.T) {
	t.Parallel()

	rec := do(nuevoRouter(t), http.MethodGet, "/tournaments?status=CANCELLED", nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestListTournamentsConFiltroDeEstadoValido(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodGet, "/tournaments?status=DRAFT&limit=10", nil)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestGetBySlugPublico(t *testing.T) {
	t.Parallel()

	r := nuevoRouter(t)
	require.Equal(t, http.StatusCreated, do(r, http.MethodPost, "/tournaments", cuerpoAlta()).Code)

	rec := do(r, http.MethodGet, "/tournaments/copa-2026", nil)
	require.Equal(t, http.StatusOK, rec.Code)

	var env envelope[TournamentResponse]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	assert.Equal(t, "copa-2026", env.Data.Slug)
}

func TestGetBySlugPublicoInexistente(t *testing.T) {
	t.Parallel()

	rec := do(nuevoRouter(t), http.MethodGet, "/tournaments/no-existe", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestRutasAdminExigenRolAdmin(t *testing.T) {
	t.Parallel()

	r := chi.NewRouter()
	svc := uc.New(uc.Deps{Repo: newRepoFake(), Clock: clockFake()})
	RegisterRoutes(r, NewHandler(Deps{Service: svc}))

	req := httptest.NewRequest(http.MethodGet, "/tournaments", nil)
	ctx := ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "capitan-1",
		Role:   contract.RoleCaptain,
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req.WithContext(ctx))

	require.Equal(t, http.StatusForbidden, rec.Code)
}

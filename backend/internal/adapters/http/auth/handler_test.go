package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	authuc "github.com/copaurb/futsalpro/backend/internal/usecase/auth"
)

// stubRepo es un repositorio minimo para probar el handler HTTP.
type stubRepo struct {
	users map[string]domainauth.User
	teams map[string]domainauth.CaptainCredential
}

func (r *stubRepo) FindUserByEmail(ctx context.Context, email string) (domainauth.User, error) {
	u, ok := r.users[email]
	if !ok {
		return domainauth.User{}, contract.NotFound("usuario no encontrado")
	}
	return u, nil
}

func (r *stubRepo) FindUserByID(ctx context.Context, id string) (domainauth.User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return domainauth.User{}, contract.NotFound("usuario no encontrado")
}

func (r *stubRepo) CreateRefreshToken(ctx context.Context, token domainauth.RefreshToken) error {
	return nil
}

func (r *stubRepo) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (domainauth.RefreshToken, error) {
	return domainauth.RefreshToken{}, contract.NotFound("refresh token no encontrado")
}

func (r *stubRepo) RevokeRefreshToken(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	return nil
}

func (r *stubRepo) FindTeamByAccessCode(ctx context.Context, accessCode string) (domainauth.CaptainCredential, error) {
	t, ok := r.teams[accessCode]
	if !ok {
		return domainauth.CaptainCredential{}, contract.NotFound("equipo no encontrado")
	}
	return t, nil
}

func (r *stubRepo) FindTeamByInvitationToken(ctx context.Context, token string) (domainauth.CaptainCredential, error) {
	return domainauth.CaptainCredential{}, contract.NotFound("equipo no encontrado")
}

// newTestHandler monta el router del modulo con un servicio de prueba.
func newTestHandler(t *testing.T, repo *stubRepo) http.Handler {
	t.Helper()
	hasher := authuc.NewArgon2Hasher()
	clk := clock.NewFake(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	tokens := authuc.NewTokenService([]byte("secreto-de-prueba-de-32-caracteres-min"),
		15*time.Minute, 30*24*time.Hour, repo, clk, idgen.New())
	svc := authuc.NewService(repo, hasher, tokens, nil, domainauth.DefaultPINLength)

	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(Deps{Service: svc, AccessTokenTTLSeconds: 900}))
	return r
}

// doRequest envia una peticion y devuelve el codigo y el envelope.
func doRequest(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var envelope map[string]any
	if rec.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	}
	return rec.Code, envelope
}

// TestLoginHandlerExitoso comprueba el endpoint de login y su envelope.
func TestLoginHandlerExitoso(t *testing.T) {
	hasher := authuc.NewArgon2Hasher()
	hash, err := hasher.Hash("clave-larga")
	require.NoError(t, err)

	repo := &stubRepo{users: map[string]domainauth.User{
		"admin@corpo.com": {
			ID:           "user-1",
			Email:        "admin@corpo.com",
			FullName:     "Admin",
			PasswordHash: hash,
			Role:         contract.RoleAdmin,
			IsActive:     true,
		},
	}}

	h := newTestHandler(t, repo)
	code, envelope := doRequest(t, h, http.MethodPost, "/api/v1/auth/login",
		`{"email":"admin@corpo.com","password":"clave-larga"}`)
	require.Equal(t, http.StatusOK, code)

	data, ok := envelope["data"].(map[string]any)
	require.True(t, ok)
	require.NotEmpty(t, data["accessToken"])
	require.NotEmpty(t, data["refreshToken"])
	require.Equal(t, "Bearer", data["tokenType"])
	require.Equal(t, "ADMIN", data["role"])
}

// TestLoginHandlerValidacion comprueba que un body invalido devuelve un
// error de validacion con el detalle del campo.
func TestLoginHandlerValidacion(t *testing.T) {
	repo := &stubRepo{users: map[string]domainauth.User{}}
	h := newTestHandler(t, repo)

	code, envelope := doRequest(t, h, http.MethodPost, "/api/v1/auth/login",
		`{"email":"no-es-un-email","password":""}`)
	require.Equal(t, http.StatusBadRequest, code)

	errPayload, ok := envelope["error"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, contract.ErrValidation, errPayload["code"])
}

// TestLoginHandlerJSONEstricto comprueba que un campo desconocido se
// rechaza (evita typos silenciosos del cliente).
func TestLoginHandlerJSONEstricto(t *testing.T) {
	repo := &stubRepo{users: map[string]domainauth.User{}}
	h := newTestHandler(t, repo)

	code, _ := doRequest(t, h, http.MethodPost, "/api/v1/auth/login",
		`{"email":"admin@corpo.com","password":"x","campoRaro":true}`)
	require.Equal(t, http.StatusBadRequest, code)
}

// TestCaptainLoginHandlerPINInvalido comprueba que un PIN que no es de 6
// digitos devuelve 400 con detalle por campo.
func TestCaptainLoginHandlerPINInvalido(t *testing.T) {
	repo := &stubRepo{users: map[string]domainauth.User{}, teams: map[string]domainauth.CaptainCredential{}}
	h := newTestHandler(t, repo)

	code, envelope := doRequest(t, h, http.MethodPost, "/api/v1/auth/captain/login",
		`{"accessCode":"ABCD1234","pin":"12"}`)
	require.Equal(t, http.StatusBadRequest, code)

	errPayload, ok := envelope["error"].(map[string]any)
	require.True(t, ok)
	details, ok := errPayload["details"].(map[string]any)
	require.True(t, ok)
	require.Contains(t, details, "pin")
}

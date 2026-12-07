package auth

import (
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/usecase/auth"
)

// Deps son las dependencias del handler de autenticacion.
type Deps struct {
	// Service es el caso de uso de autenticacion (obligatorio).
	Service *auth.Service
	// AccessTokenTTL son los segundos de validez del access token, que se
	// devuelven en la respuesta para que el cliente renueve a tiempo.
	AccessTokenTTLSeconds int
}

// Handler adapta HTTP al caso de uso de autenticacion.
//
// No contiene logica de negocio: solo traduce HTTP <-> caso de uso.
type Handler struct {
	service *auth.Service
	ttl     int
}

// NewHandler construye el handler con sus dependencias.
func NewHandler(deps Deps) *Handler {
	return &Handler{service: deps.Service, ttl: deps.AccessTokenTTLSeconds}
}

// Login autentica a un administrador o arbitro.
//
// POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	out, err := h.service.Login(r.Context(), auth.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, TokenResponse{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		TokenType:    tokenType,
		ExpiresIn:    h.ttl,
		Role:         string(out.Role),
		UserID:       out.UserID,
		FullName:     out.FullName,
	})
}

// Refresh renueva la sesion rotando el refresh token.
//
// POST /api/v1/auth/refresh
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	out, err := h.service.Refresh(r.Context(), auth.RefreshInput{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, TokenResponse{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		TokenType:    tokenType,
		ExpiresIn:    h.ttl,
		Role:         string(out.Role),
		UserID:       out.UserID,
	})
}

// CaptainLogin autentica a un capitan con codigo de equipo (o token de
// invitacion) y PIN.
//
// POST /api/v1/auth/captain/login
func (h *Handler) CaptainLogin(w http.ResponseWriter, r *http.Request) {
	var req CaptainLoginRequest
	if err := respond.DecodeStrictJSON(w, r, &req); err != nil {
		respond.Error(w, r, err)
		return
	}

	out, err := h.service.CaptainLogin(r.Context(), auth.CaptainLoginInput{
		AccessCode:      req.AccessCode,
		InvitationToken: req.InvitationToken,
		PIN:             req.PIN,
	})
	if err != nil {
		respond.Error(w, r, err)
		return
	}

	respond.OK(w, r, CaptainLoginResponse{
		AccessToken:  out.AccessToken,
		TokenType:    tokenType,
		ExpiresIn:    h.ttl,
		TeamID:       out.TeamID,
		TournamentID: out.TournamentID,
		TeamName:     out.TeamName,
	})
}

package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// refreshTokenBytes es la entropia del refresh token opaco.
//
// 32 bytes aleatorios: suficiente para que el token sea impredecible y,
// a la vez, no necesita argon2 (los refresh tokens se verifican por hash
// SHA-256, no por derivacion lenta).
const refreshTokenBytes = 32

// TokenService emite y valida los tokens de sesion.
//
// Implementa ports.TokenService: el access token es un JWT HS256 de vida
// corta y el refresh token es opaco, aleatorio y se persiste solo como
// hash SHA-256 (para poder revocarlo de inmediato).
type TokenService struct {
	secret      []byte
	accessTTL   time.Duration
	refreshTTL  time.Duration
	repo        Repository
	clock       clock.Clock
	ids         idgen.Generator
	refreshRand refreshSource
}

// refreshSource abstrae la fuente de entropia del refresh token.
type refreshSource interface {
	Read(p []byte) (int, error)
}

// NewTokenService construye el servicio de tokens.
//
// El repositorio se usa solo para persistir y revocar refresh tokens: el
// access token es stateless (JWT) y no toca la base de datos.
func NewTokenService(
	secret []byte,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	repo Repository,
	clk clock.Clock,
	ids idgen.Generator,
) *TokenService {
	return &TokenService{
		secret:      secret,
		accessTTL:   accessTTL,
		refreshTTL:  refreshTTL,
		repo:        repo,
		clock:       clk,
		ids:         ids,
		refreshRand: rand.Reader,
	}
}

// compile-time check: el servicio cumple el puerto compartido.
var _ ports.TokenService = (*TokenService)(nil)

// IssueAccessToken emite un JWT HS256 con el principal dado.
func (s *TokenService) IssueAccessToken(ctx context.Context, p contract.Principal) (string, error) {
	claims, err := s.buildClaims(p)
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsToMap(claims))
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("auth: no se pudo firmar el access token: %w", err)
	}
	return signed, nil
}

// VerifyAccessToken valida un access token y devuelve su principal.
func (s *TokenService) VerifyAccessToken(ctx context.Context, token string) (contract.Principal, error) {
	claims, err := s.parseAccessToken(token)
	if err != nil {
		return contract.Principal{}, err
	}
	return claims.Principal(), nil
}

// IssueCaptainToken emite un JWT de sesion de capitan.
//
// El token queda ligado estrictamente a su team_id y tournament_id: un
// capitan no puede operar fuera de su equipo ni de su torneo. El capitan
// no tiene fila en `users`, asi que UserID va vacio y su identidad es el
// team_id.
func (s *TokenService) IssueCaptainToken(ctx context.Context, teamID, tournamentID string) (string, error) {
	return s.IssueAccessToken(ctx, contract.Principal{
		Role:         contract.RoleCaptain,
		TournamentID: tournamentID,
		TeamID:       teamID,
	})
}

// IssueRefreshToken emite un refresh token opaco para un usuario.
//
// El token en claro solo se devuelve aqui; en la base de datos queda unico
// su hash SHA-256, de modo que una fuga de la BD no permite suplantar
// sesiones.
func (s *TokenService) IssueRefreshToken(ctx context.Context, userID string) (string, error) {
	raw := make([]byte, refreshTokenBytes)
	if _, err := s.refreshRand.Read(raw); err != nil {
		return "", fmt.Errorf("auth: no se pudo generar el refresh token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	record := domainauth.RefreshToken{
		UserID:    userID,
		TokenHash: HashRefreshToken(token),
		ExpiresAt: s.clock.NowUTC().Add(s.refreshTTL),
	}
	if err := s.repo.CreateRefreshToken(ctx, record); err != nil {
		return "", err
	}
	return token, nil
}

// ConsumeRefreshToken valida y revoca un refresh token.
//
// Devuelve el user_id al que pertenece. Revocar en el momento del consumo
// es lo que hace posible la rotacion: un refresh token robado solo sirve
// una vez.
func (s *TokenService) ConsumeRefreshToken(ctx context.Context, token string) (string, error) {
	if strings.TrimSpace(token) == "" {
		return "", domainauth.ErrTokenInvalid()
	}
	hash := HashRefreshToken(token)

	record, err := s.repo.FindRefreshTokenByHash(ctx, hash)
	if err != nil {
		if contract.AsAppError(err).Code == contract.ErrNotFound {
			return "", domainauth.ErrTokenInvalid()
		}
		return "", err
	}
	if record.RevokedAt != nil {
		return "", domainauth.ErrTokenRevoked()
	}
	if !record.ExpiresAt.After(s.clock.NowUTC()) {
		return "", domainauth.ErrTokenExpired()
	}
	if err := s.repo.RevokeRefreshToken(ctx, hash, s.clock.NowUTC()); err != nil {
		return "", err
	}
	return record.UserID, nil
}

// buildClaims arma los claims del access token a partir del principal.
func (s *TokenService) buildClaims(p contract.Principal) (domainauth.Claims, error) {
	now := s.clock.NowUTC()
	jti, err := s.ids.UUID()
	if err != nil {
		return domainauth.Claims{}, fmt.Errorf("auth: no se pudo generar el jti: %w", err)
	}

	claims := domainauth.Claims{
		Subject:      p.UserID,
		Role:         p.Role,
		TournamentID: p.TournamentID,
		TeamID:       p.TeamID,
		IssuedAt:     now.Unix(),
		ExpiresAt:    now.Add(s.accessTTL).Unix(),
		JTI:          jti,
	}
	if err := claims.Validate(); err != nil {
		return domainauth.Claims{}, err
	}
	return claims, nil
}

// parseAccessToken valida firma, formato y claims de un access token.
func (s *TokenService) parseAccessToken(token string) (domainauth.Claims, error) {
	if strings.TrimSpace(token) == "" {
		return domainauth.Claims{}, domainauth.ErrTokenInvalid()
	}

	parsed, err := jwt.Parse(token,
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("auth: metodo de firma no soportado: %v", t.Header["alg"])
			}
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(func() time.Time { return s.clock.NowUTC() }),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return domainauth.Claims{}, domainauth.ErrTokenExpired()
		}
		return domainauth.Claims{}, domainauth.ErrTokenInvalid()
	}

	mapClaims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return domainauth.Claims{}, domainauth.ErrTokenInvalid()
	}

	claims, err := claimsFromMap(mapClaims)
	if err != nil {
		return domainauth.Claims{}, err
	}
	if err := claims.Validate(); err != nil {
		return domainauth.Claims{}, err
	}
	return claims, nil
}

// HashRefreshToken calcula el hash SHA-256 en hexadecimal de un refresh
// token. Es el unico valor que se guarda en la base de datos.
func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// claimsToMap traduce los claims del dominio a un MapClaims serializable.
//
// El claim `sub` se omite cuando va vacio: el capitan no tiene usuario en
// la tabla `users`, su identidad es el team_id.
func claimsToMap(c domainauth.Claims) jwt.MapClaims {
	m := jwt.MapClaims{
		"role": string(c.Role),
		"exp":  c.ExpiresAt,
		"iat":  c.IssuedAt,
		"jti":  c.JTI,
	}
	if c.Subject != "" {
		m["sub"] = c.Subject
	}
	if c.TournamentID != "" {
		m["tournament_id"] = c.TournamentID
	}
	if c.TeamID != "" {
		m["team_id"] = c.TeamID
	}
	return m
}

// claimsFromMap traduce un MapClaims del JWT a los claims del dominio.
func claimsFromMap(m jwt.MapClaims) (domainauth.Claims, error) {
	claims := domainauth.Claims{
		Subject:      stringClaim(m, "sub"),
		TournamentID: stringClaim(m, "tournament_id"),
		TeamID:       stringClaim(m, "team_id"),
		JTI:          stringClaim(m, "jti"),
	}

	role := stringClaim(m, "role")
	if role == "" {
		return domainauth.Claims{}, domainauth.ErrTokenInvalid()
	}
	claims.Role = contract.Role(role)

	exp, err := intClaim(m, "exp")
	if err != nil {
		return domainauth.Claims{}, err
	}
	claims.ExpiresAt = exp

	iat, err := intClaim(m, "iat")
	if err != nil {
		return domainauth.Claims{}, err
	}
	claims.IssuedAt = iat

	return claims, nil
}

// stringClaim lee un claim de tipo string, tolerando su ausencia.
func stringClaim(m jwt.MapClaims, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// intClaim lee un claim numerico entero.
func intClaim(m jwt.MapClaims, key string) (int64, error) {
	switch v := m[key].(type) {
	case float64:
		return int64(v), nil
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, domainauth.ErrTokenInvalid()
		}
		return n, nil
	default:
		return 0, domainauth.ErrTokenInvalid()
	}
}

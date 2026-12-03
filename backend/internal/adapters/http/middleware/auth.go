package middleware

import (
	"net/http"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/respond"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Authenticate exige un access token valido y lo deposita en el contexto.
//
// Acepta el token via header Authorization: Bearer <token>.
func Authenticate(tokens ports.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				respond.Error(w, r, contract.Unauthorized("falta el token de autenticacion"))
				return
			}

			principal, err := tokens.VerifyAccessToken(r.Context(), token)
			if err != nil {
				respond.Error(w, r, contract.Unauthorized("token de autenticacion invalido o expirado"))
				return
			}

			ctx := ports.WithPrincipal(r.Context(), principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole exige que el principal autenticado tenga uno de los roles dados.
func RequireRole(roles ...contract.Role) func(http.Handler) http.Handler {
	allowed := make(map[contract.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, err := ports.MustPrincipal(r.Context())
			if err != nil {
				respond.Error(w, r, err)
				return
			}
			if !allowed[principal.Role] {
				respond.Error(w, r, contract.Forbidden("no tienes permisos para esta operacion"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// bearerToken extrae el token del header Authorization.
func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	const prefix = "Bearer "
	if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return ""
}

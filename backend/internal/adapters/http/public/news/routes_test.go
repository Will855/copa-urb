package news

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// TestRegisterRoutesMontaLosEndpointsEsperados comprueba que las rutas
// publica y de administracion quedan donde las espera la API v1.
//
// Se verifica el patron de ruta que casa chi, no el codigo de respuesta:
// un 404 de dominio (noticia inexistente) no debe confundirse con una
// ruta no montada.
func TestRegisterRoutesMontaLosEndpointsEsperados(t *testing.T) {
	h, _ := newTestHandler()

	r := chi.NewRouter()
	RegisterRoutes(r, h)

	// chi.Walk enumera las rutas montadas: (patron, metodo, handler).
	registered := map[string]bool{}
	require.NoError(t, chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		registered[method+" "+route] = true
		return nil
	}))

	for _, key := range []string{
		"GET /api/v1/news",
		"GET /api/v1/home",
		"GET /api/v1/time",
		"POST /api/v1/admin/news",
		"PATCH /api/v1/admin/news/{newsId}",
		"DELETE /api/v1/admin/news/{newsId}",
	} {
		assert.True(t, registered[key], "deberia estar registrada la ruta %s", key)
	}
}

// TestRegisterRoutesExigeRolAdmin verifica que las rutas de administracion
// rechazan a quien no es ADMIN.
func TestRegisterRoutesExigeRolAdmin(t *testing.T) {
	h, _ := newTestHandler()

	r := chi.NewRouter()
	RegisterRoutes(r, h)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/news", nil)
	req = req.WithContext(ports.WithPrincipal(req.Context(), contract.Principal{
		UserID: "u1", Role: contract.RoleReferee,
	}))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusForbidden, rec.Code)
}

// TestRutasPublicasNoExigenAutenticacion comprueba que las rutas publicas
// son accesibles sin principal.
func TestRutasPublicasNoExigenAutenticacion(t *testing.T) {
	h, _ := newTestHandler()

	r := chi.NewRouter()
	RegisterRoutes(r, h)

	for _, path := range []string{"/api/v1/news", "/api/v1/home", "/api/v1/time"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, path)
	}
}

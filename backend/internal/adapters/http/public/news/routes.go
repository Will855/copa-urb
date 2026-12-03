package news

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/http/middleware"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// BasePath es el prefijo de la API v1.
const BasePath = "/api/v1"

// RegisterRoutes monta los endpoints del modulo news.
//
// Se registran sobre el router raiz: las rutas publicas (news, home, time)
// y las de administracion (admin/news), que exigen rol ADMIN.
//
// La autenticacion se aplica con el middleware que recibe la peticion: si
// el integrador ya aplico middleware.Authenticate en un router padre, el
// principal esta disponible y RequireRole solo verifica el rol.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route(BasePath, func(r chi.Router) {
		r.Get("/news", h.ListNews)
		r.Get("/home", h.Home)
		r.Get("/time", h.Time)

		r.Route("/admin", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(contract.RoleAdmin))
				r.Post("/news", h.CreateNews)
				r.Patch("/news/{newsId}", h.UpdateNews)
				r.Delete("/news/{newsId}", h.DeleteNews)
			})
		})
	})
}

// RegisterPublicRoutes monta solo los endpoints publicos del modulo.
//
// Util cuando la integracion prefiere agrupar las rutas publicas de todos
// los modulos bajo un mismo router.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get(BasePath+"/news", h.ListNews)
	r.Get(BasePath+"/home", h.Home)
	r.Get(BasePath+"/time", h.Time)
}

// RegisterAdminRoutes monta solo los endpoints de administracion.
//
// Requiere que el router ya tenga aplicado middleware.Authenticate.
func RegisterAdminRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireRole(contract.RoleAdmin))
		r.Post(BasePath+"/admin/news", h.CreateNews)
		r.Patch(BasePath+"/admin/news/{newsId}", h.UpdateNews)
		r.Delete(BasePath+"/admin/news/{newsId}", h.DeleteNews)
	})
}

// compile-time check: la firma de RegisterRoutes es la que espera la
// integracion (chi.Router, *Handler).
var _ func(chi.Router, *Handler) = RegisterRoutes

// silence unused import si http no se usa mas adelante.
var _ = http.StatusOK

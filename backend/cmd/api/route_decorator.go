package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// routeDecorator envuelve un chi.Router para decorate rutas concretas sin
// tocar el modulo que las registra.
//
// Sirve para dos cosas que la integracion necesita y que un RegisterRoutes
// monolitico no permite:
//   - omitir una ruta que otro modulo ya cubre (evita la colision de
//     POST /auth/captain/login entre auth y captain);
//   - aplicar un middleware solo a una ruta sensible (rate limit anti
//     fuerza bruta en login y canje de invitacion).
//
// Todo lo demas se delega tal cual al router envuelto.
type routeDecorator struct {
	chi.Router

	skip map[string]bool
	wrap map[string]func(http.Handler) http.Handler
}

// newRouteDecorator crea el decorador con las reglas de POST a aplicar.
func newRouteDecorator(r chi.Router) *routeDecorator {
	return &routeDecorator{
		Router: r,
		skip:   map[string]bool{},
		wrap:   map[string]func(http.Handler) http.Handler{},
	}
}

// skipPost omite el registro de un POST.
func (d *routeDecorator) skipPost(pattern string) *routeDecorator {
	d.skip[http.MethodPost+" "+pattern] = true
	return d
}

// wrapPost aplica un middleware solo a un POST concreto.
func (d *routeDecorator) wrapPost(pattern string, mw func(http.Handler) http.Handler) *routeDecorator {
	d.wrap[http.MethodPost+" "+pattern] = mw
	return d
}

// Post intercepta el registro de rutas POST.
func (d *routeDecorator) Post(pattern string, h http.HandlerFunc) {
	key := http.MethodPost + " " + pattern

	if d.skip[key] {
		return
	}
	if mw, ok := d.wrap[key]; ok {
		d.Router.Post(pattern, mw(h).ServeHTTP)
		return
	}
	d.Router.Post(pattern, h)
}

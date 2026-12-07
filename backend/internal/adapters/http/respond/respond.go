// Package respond centraliza la escritura de respuestas JSON de la API.
//
// Todo handler HTTP debe usar estas funciones: asi el envelope
// {data, meta} / {error} es consistente en toda la superficie.
package respond

import (
	"encoding/json"
	"net/http"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// OK escribe una respuesta de exito con envelope {data}.
func OK(w http.ResponseWriter, r *http.Request, data any) {
	write(w, http.StatusOK, contract.Envelope{Data: data})
}

// OKWithMeta escribe una respuesta de exito con envelope {data, meta}.
func OKWithMeta(w http.ResponseWriter, r *http.Request, data any, meta contract.Meta) {
	write(w, http.StatusOK, contract.Envelope{Data: data, Meta: &meta})
}

// Created escribe una respuesta 201.
func Created(w http.ResponseWriter, r *http.Request, data any) {
	write(w, http.StatusCreated, contract.Envelope{Data: data})
}

// Status escribe una respuesta de exito con un status HTTP arbitrario.
//
// Se usa cuando el status no es 200/201/204 pero la respuesta sigue siendo
// un envelope de exito (p. ej. 503 en /readyz con el detalle de checks).
func Status(w http.ResponseWriter, r *http.Request, status int, data any) {
	write(w, status, contract.Envelope{Data: data})
}

// NoContent escribe una respuesta 204 sin cuerpo.
func NoContent(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// Error escribe una respuesta de error a partir de un error de aplicacion.
// Los errores no-AppError se convierten en INTERNAL_ERROR generico: nunca
// se filtra el detalle tecnico al cliente.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	ae := contract.AsAppError(err)
	write(w, ae.HTTPStatus(), contract.Envelope{
		Error: &contract.ErrorPayload{
			Code:    ae.Code,
			Message: ae.Message,
			Details: ae.Details,
		},
	})
}

// write serializa el envelope y lo envia.
func write(w http.ResponseWriter, status int, env contract.Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

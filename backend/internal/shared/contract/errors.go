package contract

import (
	"errors"
	"net/http"
)

// AppError es el error de negocio canonico del sistema.
//
// El nucleo de dominio solo conoce este tipo: nunca devuelve errores HTTP.
// Los adaptadores traducen codigo -> status HTTP via HTTPStatus.
type AppError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`

	cause error
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }
func (e *AppError) Unwrap() error { return e.cause }

// WithDetails adjunta contexto estructurado al error (p. ej. campos fallidos).
func (e *AppError) WithDetails(d map[string]any) *AppError {
	e.Details = d
	return e
}

// WithCause guarda la causa raiz para logging interno.
func (e *AppError) WithCause(err error) *AppError {
	e.cause = err
	return e
}

// Codigos de error estables, consumidos por el frontend PWA.
const (
	ErrValidation         = "VALIDATION_ERROR"
	ErrUnauthorized       = "UNAUTHORIZED"
	ErrForbidden          = "FORBIDDEN"
	ErrNotFound           = "NOT_FOUND"
	ErrConflict           = "CONFLICT"
	ErrRegistrationClosed = "REGISTRATION_CLOSED"
	ErrInvalidState       = "INVALID_STATE"
	ErrRateLimited        = "RATE_LIMITED"
	ErrInternal           = "INTERNAL_ERROR"
	ErrIdempotency        = "IDEMPOTENCY_CONFLICT"
	ErrPayloadTooLarge    = "PAYLOAD_TOO_LARGE"
)

// New crea un AppError con codigo y mensaje.
func New(code, msg string) *AppError {
	return &AppError{Code: code, Message: msg}
}

// Validation crea un error de validacion con detalle por campo.
func Validation(msg string, details map[string]any) *AppError {
	return &AppError{Code: ErrValidation, Message: msg, Details: details}
}

// Unauthorized crea un error de credenciales ausentes o invalidas.
func Unauthorized(msg string) *AppError { return New(ErrUnauthorized, msg) }

// Forbidden crea un error de permisos insuficientes.
func Forbidden(msg string) *AppError { return New(ErrForbidden, msg) }

// NotFound crea un error de recurso inexistente.
func NotFound(msg string) *AppError { return New(ErrNotFound, msg) }

// Conflict crea un error de conflicto de estado o unicidad.
func Conflict(msg string) *AppError { return New(ErrConflict, msg) }

// InvalidState crea un error de transicion de estado no permitida.
func InvalidState(msg string) *AppError { return New(ErrInvalidState, msg) }

// Internal envuelve un error tecnico sin filtrar detalles al cliente.
func Internal(cause error) *AppError {
	return &AppError{Code: ErrInternal, Message: "internal server error", cause: cause}
}

// HTTPStatus mapea el codigo de error al status HTTP equivalente.
func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case ErrValidation:
		return http.StatusBadRequest
	case ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden, ErrRegistrationClosed:
		return http.StatusForbidden
	case ErrNotFound:
		return http.StatusNotFound
	case ErrConflict, ErrIdempotency:
		return http.StatusConflict
	case ErrInvalidState:
		return http.StatusUnprocessableEntity
	case ErrRateLimited:
		return http.StatusTooManyRequests
	case ErrPayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}

// AsAppError extrae un *AppError de la cadena de errores, o lo convierte en
// un error interno generico (sin filtrar el detalle tecnico al cliente).
func AsAppError(err error) *AppError {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}

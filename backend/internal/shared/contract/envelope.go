package contract

// Envelope es la forma estandar de toda respuesta JSON de la API.
//
//	exito:  { "data": {...}, "meta": {...} }
//	error:  { "error": { "code": "...", "message": "...", "details": {...} } }
type Envelope struct {
	Data  any            `json:"data,omitempty"`
	Meta  *Meta          `json:"meta,omitempty"`
	Error *ErrorPayload `json:"error,omitempty"`
}

// Meta contiene metadatos de la respuesta (request id, paginacion).
type Meta struct {
	RequestID string `json:"request_id,omitempty"`
	Page      *Page  `json:"page,omitempty"`
}

// Page describe la paginacion de un listado.
type Page struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

// ErrorPayload es la representacion serializable de un error de aplicacion.
type ErrorPayload struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

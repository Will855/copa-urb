package respond

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// MaxPayloadBytes es el limite maximo de cuerpo de peticion (64 KB).
const MaxPayloadBytes = 64 * 1024

// DecodeJSON lee y valida el cuerpo JSON de una peticion.
//
// Devuelve un *contract.AppError de tipo VALIDATION_ERROR si el cuerpo es
// invalido, o PAYLOAD_TOO_LARGE si excede el limite.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxPayloadBytes)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return contract.New(contract.ErrPayloadTooLarge, "payload excede el limite permitido")
		}
		return contract.Validation("no se pudo leer el cuerpo de la peticion", nil)
	}

	if len(body) == 0 {
		return contract.Validation("el cuerpo de la peticion es obligatorio", nil)
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return contract.Validation("el cuerpo de la peticion no es JSON valido", map[string]any{
			"reason": err.Error(),
		})
	}
	return nil
}

// DecodeStrictJSON es como DecodeJSON pero rechaza campos desconocidos,
//useful para detectar typos del cliente.
func DecodeStrictJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxPayloadBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return contract.New(contract.ErrPayloadTooLarge, "payload excede el limite permitido")
		}
		if strings.Contains(err.Error(), "unknown field") {
			return contract.Validation("el cuerpo contiene campos desconocidos", map[string]any{
				"reason": err.Error(),
			})
		}
		return contract.Validation("el cuerpo de la peticion no es JSON valido", map[string]any{
			"reason": err.Error(),
		})
	}
	return nil
}

// QueryInt lee un parametro de query string como entero.
func QueryInt(r *http.Request, key string, def int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return def
	}
	return n
}

// QueryBool lee un parametro de query string como booleano.
func QueryBool(r *http.Request, key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	switch v {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return def
	}
}

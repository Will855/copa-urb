package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// windowScript incrementa el contador de la ventana y fija su caducidad
// SOLO cuando la ventana se abre (primer incremento).
//
// Fijar el TTL en cada peticion (INCR + EXPIRE) haria que la ventana nunca
// caducase mientras llegue trafico continuo: el contador creceria sin limite
// y, superado el limite, todas las peticiones se rechazarian hasta que el
// trafico se detuviese un minuto entero. Un visor con la portada abierta
// (que refresca cada 10 s) basta para provocar ese bloqueo.
//
// El script es atomico: no hay ventana entre el INCR y el EXPIRE en la que
// un fallo dejaria una clave sin caducidad.
var windowScript = goredis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return n
`)

// RateLimiter implementa ports.RateLimiter con ventana fija sobre Redis.
//
// Endpoints publicos: limite por IP (cache HTTP corto aparte).
// Endpoints sensibles (login, canje, PIN): limite estricto anti brute force.
type RateLimiter struct {
	rdb *goredis.Client
}

// NewRateLimiter crea el limitador de peticiones.
func NewRateLimiter(rdb *goredis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

// Allow registra un intento y reporta si esta permitido.
//
// La ventana es fija: dura windowSeconds desde la primera peticion y luego
// el contador vuelve a cero.
func (l *RateLimiter) Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	winKey := fmt.Sprintf("ratelimit:%s", key)

	count, err := windowScript.Run(ctx, l.rdb, []string{winKey}, windowSeconds).Int64()
	if err != nil {
		return false, err
	}

	return count <= int64(limit), nil
}

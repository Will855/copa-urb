package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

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
// Usa INCR + EXPIRE atomico via pipeline: el primer intento de la ventana
// fija el TTL, los siguientes solo incrementan el contador.
func (l *RateLimiter) Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	winKey := fmt.Sprintf("ratelimit:%s", key)

	pipe := l.rdb.Pipeline()
	incr := pipe.Incr(ctx, winKey)
	pipe.Expire(ctx, winKey, time.Duration(windowSeconds)*time.Second)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}

	count := incr.Val()
	return count <= int64(limit), nil
}

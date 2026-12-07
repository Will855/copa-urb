package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Cache implementa ports.Cache sobre Redis.
//
// Se usa para cachear la tabla de posiciones y el agregado de portada con
// TTL corto (5-15s), invalidado cuando ocurren eventos de partido.
type Cache struct {
	rdb *goredis.Client
}

// NewCache crea el adaptador de cache.
func NewCache(rdb *goredis.Client) *Cache { return &Cache{rdb: rdb} }

// Get devuelve el valor cacheado. Devuelve redis.Nil si no existe.
func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}
	return val, nil
}

// Set guarda un valor con la duracion indicada.
func (c *Cache) Set(ctx context.Context, key string, value []byte, ttlSeconds int) error {
	return c.rdb.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}

// Delete invalida una clave.
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// DeletePrefix invalida todas las claves con el prefijo dado.
//
// Se usa al invalidar la tabla de posiciones de un torneo cuando cambia
// un evento: standings:<tournamentId>:...
func (c *Cache) DeletePrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	for {
		keys, next, err := c.rdb.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		if next == 0 {
			return nil
		}
		cursor = next
	}
}

// ErrCacheMiss indica que la clave no existe en cache.
var ErrCacheMiss = errors.New("redis: cache miss")

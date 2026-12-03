package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Client envuelve la conexion a Redis.
type Client struct {
	rdb *goredis.Client
}

// NewClient crea el cliente Redis y verifica la conectividad.
func NewClient(ctx context.Context, addr, password string, db int) (*Client, error) {
	rdb := goredis.NewClient(&goredis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     20,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("redis: ping fallido: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

// Health verifica que Redis responde. Lo usa el endpoint /readyz.
func (c *Client) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return c.rdb.Ping(ctx).Err()
}

// Close cierra la conexion.
func (c *Client) Close() error { return c.rdb.Close() }

// Raw expone el cliente para los adaptadores de cache y pubsub.
func (c *Client) Raw() *goredis.Client { return c.rdb }

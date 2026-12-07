package health

import (
	"context"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/adapters/redis"
)

// postgresChecker adapta el pool de Postgres a la interfaz Checker.
type postgresChecker struct {
	pool *postgres.Pool
}

// NewPostgresChecker crea el checker de PostgreSQL.
func NewPostgresChecker(pool *postgres.Pool) Checker {
	return &postgresChecker{pool: pool}
}

func (c *postgresChecker) Name() string { return "postgres" }

func (c *postgresChecker) Check(ctx context.Context) error { return c.pool.Health(ctx) }

// redisChecker adapta el cliente de Redis a la interfaz Checker.
type redisChecker struct {
	client *redis.Client
}

// NewRedisChecker crea el checker de Redis.
func NewRedisChecker(client *redis.Client) Checker {
	return &redisChecker{client: client}
}

func (c *redisChecker) Name() string { return "redis" }

func (c *redisChecker) Check(ctx context.Context) error { return c.client.Health(ctx) }

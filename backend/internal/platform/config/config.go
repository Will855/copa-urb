package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config es la configuracion completa de la API, cargada desde variables
// de entorno. Se lee una vez al arranque y se pasa por puntero.
type Config struct {
	Env                   string
	HTTPAddr              string
	PublicBaseURL         string
	DatabaseURL           string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	JWTSecret             []byte
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	ArgonTime             uint32
	ArgonMemory           uint32
	ArgonThreads          uint8
	ArgonKeyLen           uint32
	RateLimitPublicPerMin int
	RateLimitAuthPerMin   int
	CacheTTL              time.Duration
	ShutdownTimeout       time.Duration
	ClockTypeFallback     string
	CORSOrigins           []string
}

// IsProduction indica si el entorno es de produccion.
func (c *Config) IsProduction() bool { return c.Env == "production" }

// Load lee la configuracion del entorno. Falla si falta una variable critica.
func Load() (*Config, error) {
	cfg := &Config{
		Env:                   env("APP_ENV", "development"),
		HTTPAddr:              env("HTTP_ADDR", ":8080"),
		PublicBaseURL:         env("PUBLIC_BASE_URL", "http://localhost:8080"),
		DatabaseURL:           env("DATABASE_URL", ""),
		RedisAddr:             env("REDIS_ADDR", ""),
		RedisPassword:         env("REDIS_PASSWORD", ""),
		RedisDB:               envInt("REDIS_DB", 0),
		AccessTokenTTL:        envDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:       envDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		ArgonTime:             uint32(envInt("ARGON_TIME", 1)),
		ArgonMemory:           uint32(envInt("ARGON_MEMORY", 65536)),
		ArgonThreads:          uint8(envInt("ARGON_THREADS", 4)),
		ArgonKeyLen:           uint32(envInt("ARGON_KEYLEN", 32)),
		RateLimitPublicPerMin: envInt("RATE_LIMIT_PUBLIC_PER_MIN", 120),
		RateLimitAuthPerMin:   envInt("RATE_LIMIT_AUTH_PER_MIN", 5),
		CacheTTL:              envDuration("CACHE_TTL", 5*time.Second),
		ShutdownTimeout:       envDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
		ClockTypeFallback:     env("CLOCK_TYPE_FALLBACK", "STOPPAGE"),
		CORSOrigins:           envList("CORS_ORIGINS", []string{"http://localhost:5173"}),
	}

	secret := env("JWT_SECRET", "")
	if secret == "" {
		return nil, fmt.Errorf("config: JWT_SECRET es obligatorio")
	}
	if len(secret) < 32 {
		return nil, fmt.Errorf("config: JWT_SECRET debe tener al menos 32 caracteres")
	}
	cfg.JWTSecret = []byte(secret)

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL es obligatorio")
	}
	return cfg, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return d
		}
	}
	return def
}

// envList lee una variable separada por comas, descartando entradas vacias.
func envList(key string, def []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}

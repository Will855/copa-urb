package redis

import (
	"context"
	"os"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// nuevoLimitadorDePrueba conecta con el Redis de pruebas (REDIS_ADDR).
//
// Si no hay Redis configurado, la prueba se salta: el limitador solo se
// puede verificar contra un Redis real.
func nuevoLimitadorDePrueba(t *testing.T) (*RateLimiter, *goredis.Client) {
	t.Helper()

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("requiere Redis: define REDIS_ADDR (por ejemplo localhost:6379)")
	}

	rdb := goredis.NewClient(&goredis.Options{
		Addr:     addr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	require.NoError(t, rdb.Ping(ctx).Err())

	return NewRateLimiter(rdb), rdb
}

func TestRateLimiterPermiteHastaElLimite(t *testing.T) {
	limiter, rdb := nuevoLimitadorDePrueba(t)
	ctx := context.Background()
	key := "test:limite:" + t.Name()
	t.Cleanup(func() { _ = rdb.Del(context.Background(), "ratelimit:"+key).Err() })

	for i := 1; i <= 3; i++ {
		ok, err := limiter.Allow(ctx, key, 3, 30)
		require.NoError(t, err)
		require.True(t, ok, "la peticion %d de 3 debe permitirse", i)
	}

	ok, err := limiter.Allow(ctx, key, 3, 30)
	require.NoError(t, err)
	require.False(t, ok, "la cuarta peticion supera el limite")
}

func TestRateLimiterLaVentanaNoSeDesliza(t *testing.T) {
	limiter, rdb := nuevoLimitadorDePrueba(t)
	ctx := context.Background()
	key := "test:ttl:" + t.Name()
	winKey := "ratelimit:" + key
	t.Cleanup(func() { _ = rdb.Del(context.Background(), winKey).Err() })

	_, err := limiter.Allow(ctx, key, 100, 5)
	require.NoError(t, err)
	ttlInicial, err := rdb.TTL(ctx, winKey).Result()
	require.NoError(t, err)
	require.Positive(t, ttlInicial)

	time.Sleep(1500 * time.Millisecond)

	// Con trafico continuo la caducidad NO debe volver a su valor maximo: si
	// se renovase en cada peticion, la ventana nunca se reiniciaria.
	for i := 0; i < 5; i++ {
		_, err := limiter.Allow(ctx, key, 100, 5)
		require.NoError(t, err)
	}
	ttlFinal, err := rdb.TTL(ctx, winKey).Result()
	require.NoError(t, err)
	require.Less(t, ttlFinal, ttlInicial-time.Second,
		"el TTL no debe renovarse con cada peticion: la ventana se desliza y nunca caduca")
}

func TestRateLimiterLaVentanaSeReiniciaConTraficoContinuo(t *testing.T) {
	limiter, rdb := nuevoLimitadorDePrueba(t)
	ctx := context.Background()
	key := "test:reinicio:" + t.Name()
	t.Cleanup(func() { _ = rdb.Del(context.Background(), "ratelimit:"+key).Err() })

	const limite = 5

	// t=0: se abre la ventana de 2 s con 4 peticiones.
	for i := 1; i <= 4; i++ {
		ok, err := limiter.Allow(ctx, key, limite, 2)
		require.NoError(t, err)
		require.True(t, ok, "la peticion %d de %d debe permitirse", i, limite)
	}

	time.Sleep(time.Second)

	// t=1: la quinta peticion sigue dentro de la ventana.
	ok, err := limiter.Allow(ctx, key, limite, 2)
	require.NoError(t, err)
	require.True(t, ok, "la quinta peticion de la ventana se permite")

	time.Sleep(1500 * time.Millisecond)

	// t=2.5: la ventana de 2 s (abierta en t=0) ya caduco, aunque hubo trafico
	// en t=1. El contador debe volver a cero.
	ok, err = limiter.Allow(ctx, key, limite, 2)
	require.NoError(t, err)
	require.True(t, ok, "pasada la ventana, el contador vuelve a cero aunque haya trafico continuo")
}

func TestRateLimiterClavesIndependientes(t *testing.T) {
	limiter, rdb := nuevoLimitadorDePrueba(t)
	ctx := context.Background()
	keyA := "test:a:" + t.Name()
	keyB := "test:b:" + t.Name()
	t.Cleanup(func() {
		_ = rdb.Del(context.Background(), "ratelimit:"+keyA, "ratelimit:"+keyB).Err()
	})

	_, err := limiter.Allow(ctx, keyA, 1, 30)
	require.NoError(t, err)
	ok, err := limiter.Allow(ctx, keyA, 1, 30)
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = limiter.Allow(ctx, keyB, 1, 30)
	require.NoError(t, err)
	require.True(t, ok, "agotar una clave no debe afectar a otra")
}

package public

import (
	"context"
	"errors"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
)

// fakeRepo es un repositorio en memoria para los tests del agregado.
type fakeRepo struct {
	matches     []LiveMatch
	tournaments []ActiveTournament
	news        []NewsItem
	liveCalls   int
	activeCalls int
	newsCalls   int
}

func (f *fakeRepo) LiveMatches(_ context.Context, _ int) ([]LiveMatch, error) {
	f.liveCalls++
	return f.matches, nil
}

func (f *fakeRepo) ActiveTournaments(_ context.Context, _ int) ([]ActiveTournament, error) {
	f.activeCalls++
	return f.tournaments, nil
}

func (f *fakeRepo) LatestPublishedNews(_ context.Context, limit int) ([]NewsItem, error) {
	f.newsCalls++
	if len(f.news) > limit {
		return f.news[:limit], nil
	}
	return f.news, nil
}

// fakeCache es una cache en memoria con TTL informativo.
type fakeCache struct {
	data      map[string][]byte
	getCalls  int
	setCalls  int
	ttl       int
	deleteAll int
}

func newFakeCache() *fakeCache {
	return &fakeCache{data: map[string][]byte{}}
}

func (c *fakeCache) Get(_ context.Context, key string) ([]byte, error) {
	c.getCalls++
	v, ok := c.data[key]
	if !ok {
		return nil, errCacheMiss
	}
	return v, nil
}

func (c *fakeCache) Set(_ context.Context, key string, value []byte, ttlSeconds int) error {
	c.setCalls++
	c.ttl = ttlSeconds
	c.data[key] = value
	return nil
}

func (c *fakeCache) Delete(_ context.Context, key string) error {
	c.deleteAll++
	delete(c.data, key)
	return nil
}

func (c *fakeCache) DeletePrefix(_ context.Context, _ string) error {
	c.deleteAll++
	c.data = map[string][]byte{}
	return nil
}

// errCacheMiss simula el fallo de cache del adaptador redis.
var errCacheMiss = errors.New("cache miss")

// testClock devuelve un reloj fake posicionado.
func testClock() *clock.Fake {
	return clock.NewFake(time.Date(2026, 12, 3, 20, 15, 30, 0, time.UTC))
}

package public

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

func sampleRepo() *fakeRepo {
	started := time.Date(2026, 12, 3, 20, 7, 0, 0, time.UTC)
	deadline := time.Date(2026, 12, 10, 23, 59, 0, 0, time.UTC)
	first := time.Date(2026, 12, 3, 21, 0, 0, 0, time.UTC)

	return &fakeRepo{
		matches: []LiveMatch{
			{
				MatchID:             "m1",
				TournamentID:        "tor-1",
				TournamentSlug:      "copa-2026",
				TournamentName:      "Copa 2026",
				HomeTeam:            TeamRef{ID: "t1", Name: "Los Olivos", Urbanization: "Olivos", ColorHex: "#10b981"},
				AwayTeam:            TeamRef{ID: "t2", Name: "Pinar", Urbanization: "Pinar", ColorHex: "#ef4444"},
				HomeScore:           2,
				AwayScore:           1,
				ClockPeriod:         1,
				ClockIsRunning:      true,
				ClockStartedAtUTC:   &started,
				ClockAccumulatedMS:  120000,
				HalfDurationMinutes: 15,
			},
		},
		tournaments: []ActiveTournament{
			{
				ID:                      "tor-1",
				Slug:                    "copa-2026",
				Name:                    "Copa Inter-Urb 2026",
				Status:                  "IN_PROGRESS",
				MaxTeams:                8,
				RegisteredTeams:         4,
				RegistrationDeadlineUTC: deadline,
				FirstMatchAtUTC:         &first,
			},
			{
				ID:                      "tor-2",
				Slug:                    "copa-nocturna",
				Name:                    "Copa Nocturna",
				Status:                  "OPEN",
				MaxTeams:                8,
				RegisteredTeams:         5,
				RegistrationDeadlineUTC: deadline,
			},
		},
		news: []NewsItem{
			{
				ID:             "n1",
				Title:          "Reglamento de faltas acumuladas",
				Slug:           "reglamento-faltas",
				Category:       "DISCIPLINA",
				Summary:        "Normativa de la competicion",
				IsPinned:       true,
				PublishedAtUTC: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC),
			},
			{
				ID:             "n2",
				Title:          "Cambio de horario Jornada 2",
				Slug:           "cambio-horario-j2",
				Category:       "AVISO",
				Summary:        "Se reprograma por lluvia",
				PublishedAtUTC: time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC),
			},
		},
	}
}

func TestGetHomeDevuelveLasTresSecciones(t *testing.T) {
	repo := sampleRepo()
	svc := NewService(repo, newFakeCache(), testClock())

	home, err := svc.GetHome(context.Background())
	require.NoError(t, err)

	require.Len(t, home.LiveMatches, 1, "seccion EN VIVO AHORA")
	require.Len(t, home.Tournaments, 2, "seccion PROXIMOS TORNEOS Y ACTIVOS")
	require.Len(t, home.News, 2, "seccion NOTICIAS Y COMUNICADOS")

	assert.Equal(t, "m1", home.LiveMatches[0].MatchID)
	assert.Equal(t, "Copa 2026", home.LiveMatches[0].Tournament.Name)
	assert.Equal(t, "1° Tiempo", home.LiveMatches[0].PeriodLabel)
	assert.Equal(t, 2, home.LiveMatches[0].HomeScore)
	assert.Equal(t, 1, home.LiveMatches[0].AwayScore)

	assert.Equal(t, "copa-2026", home.Tournaments[0].Slug)
	assert.Equal(t, "EN CURSO", home.Tournaments[0].StatusLabel)
	assert.Equal(t, 4, home.Tournaments[0].FreeSlots)
	assert.Equal(t, "INSCRIPCIONES", home.Tournaments[1].StatusLabel)
	assert.Equal(t, 3, home.Tournaments[1].FreeSlots)

	assert.Equal(t, "n1", home.News[0].ID)
	assert.True(t, home.News[0].IsPinned)
}

func TestGetHomeCalculaElCronometro(t *testing.T) {
	repo := sampleRepo()
	clk := testClock()
	svc := NewService(repo, newFakeCache(), clk)

	home, err := svc.GetHome(context.Background())
	require.NoError(t, err)

	clockView := home.LiveMatches[0].Clock
	assert.True(t, clockView.IsRunning)
	// 120 s acumulados + 8 min 30 s desde el arranque = 11:30.
	assert.Equal(t, int64(630000), clockView.ElapsedMS)
	assert.Equal(t, "10:30", clockView.Display)
}

func TestGetHomeUsaLaCache(t *testing.T) {
	repo := sampleRepo()
	cache := newFakeCache()
	svc := NewService(repo, cache, testClock())

	_, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, cache.setCalls)
	assert.Equal(t, HomeCacheTTL, cache.ttl)

	// La segunda llamada debe servirse desde cache.
	_, err = svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, repo.liveCalls, "no se vuelve a consultar la base de datos")
	assert.Equal(t, 1, repo.activeCalls)
	assert.Equal(t, 1, repo.newsCalls)
}

func TestGetHomeReconstruyeSiLaCacheFalla(t *testing.T) {
	repo := sampleRepo()
	cache := newFakeCache()
	// Se inyecta una entrada corrupta: debe ignorarse y reconstruirse.
	cache.data[HomeCacheKey] = []byte("{no es json")

	svc := NewService(repo, cache, testClock())

	home, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Len(t, home.LiveMatches, 1)
	assert.Equal(t, 1, repo.liveCalls, "la entrada corrupta se ignora y se reconstruye una vez")
}

func TestGetHomeSinCacheFunciona(t *testing.T) {
	svc := NewService(sampleRepo(), nil, testClock())

	home, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Len(t, home.LiveMatches, 1)
}

func TestInvalidateCache(t *testing.T) {
	cache := newFakeCache()
	svc := NewService(sampleRepo(), cache, testClock())

	_, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	require.Contains(t, cache.data, HomeCacheKey)

	svc.InvalidateCache(context.Background())
	assert.NotContains(t, cache.data, HomeCacheKey)
}

func TestGeneratedAtUTCSeRecalculaEnCadaLlamada(t *testing.T) {
	cache := newFakeCache()
	clk := testClock()
	svc := NewService(sampleRepo(), cache, clk)

	home, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Equal(t, clk.NowUTC(), home.GeneratedAtUTC)

	clk.Advance(30 * time.Second)
	home, err = svc.GetHome(context.Background())
	require.NoError(t, err)
	assert.Equal(t, clk.NowUTC(), home.GeneratedAtUTC)
}

func TestGetTimeDevuelveElTimestampDelReloj(t *testing.T) {
	clk := testClock()
	svc := NewService(sampleRepo(), newFakeCache(), clk)

	got := svc.GetTime()
	assert.Equal(t, clk.NowUTC(), got.ServerTimeUTC)
	assert.Equal(t, clk.NowUTC().UnixMilli(), got.UnixMS)
	assert.Equal(t, time.UTC, got.ServerTimeUTC.Location())
}

func TestFormatClock(t *testing.T) {
	cases := []struct {
		ms   int64
		want string
	}{
		{0, "00:00"},
		{1000, "00:01"},
		{61000, "01:01"},
		{600000, "10:00"},
		{3723000, "62:03"},
		{-5, "00:00"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, FormatClock(tc.ms))
	}
}

func TestPeriodLabel(t *testing.T) {
	assert.Equal(t, "1° Tiempo", PeriodLabel(1))
	assert.Equal(t, "2° Tiempo", PeriodLabel(2))
	assert.Equal(t, "Periodo 3", PeriodLabel(3))
}

func TestStatusLabel(t *testing.T) {
	assert.Equal(t, "INSCRIPCIONES", StatusLabel("OPEN"))
	assert.Equal(t, "EN CURSO", StatusLabel("IN_PROGRESS"))
	assert.Equal(t, "FINALIZADO", StatusLabel("FINISHED"))
}

func TestOfficialMinute(t *testing.T) {
	assert.Equal(t, 1, OfficialMinute(0, 1, 15))
	assert.Equal(t, 2, OfficialMinute(60000, 1, 15))
	assert.Equal(t, 15, OfficialMinute(14*60000, 1, 15))
	assert.Equal(t, 15, OfficialMinute(20*60000, 1, 15), "el minuto se acota a la duracion del periodo")
}

func TestSubscribeCacheInvalidation(t *testing.T) {
	bus := events.NewBus()
	cache := newFakeCache()
	svc := NewService(sampleRepo(), cache, testClock())

	cancel := svc.SubscribeCacheInvalidation(bus)
	defer cancel()

	_, err := svc.GetHome(context.Background())
	require.NoError(t, err)
	require.Contains(t, cache.data, HomeCacheKey)

	bus.Publish(events.Event{Type: events.TypeNewsPublished, Topic: events.TopicNews})
	assert.NotContains(t, cache.data, HomeCacheKey)
}

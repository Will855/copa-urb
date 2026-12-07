package news

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
	"github.com/copaurb/futsalpro/backend/internal/usecase/news"
	"github.com/copaurb/futsalpro/backend/internal/usecase/public"
)

// stubRepo implementa el puerto de noticias en memoria.
type stubRepo struct {
	posts []domainnews.NewsPost
}

func (s *stubRepo) Create(_ context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	post.ID = "n-" + post.Slug
	s.posts = append(s.posts, post)
	return post, nil
}

func (s *stubRepo) Update(_ context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	for i, p := range s.posts {
		if p.ID == post.ID {
			s.posts[i] = post
			return post, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (s *stubRepo) GetByID(_ context.Context, id string) (domainnews.NewsPost, error) {
	for _, p := range s.posts {
		if p.ID == id {
			return p, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (s *stubRepo) GetBySlug(_ context.Context, slug string) (domainnews.NewsPost, error) {
	for _, p := range s.posts {
		if p.Slug == slug {
			return p, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (s *stubRepo) Delete(_ context.Context, id string) error {
	for i, p := range s.posts {
		if p.ID == id {
			s.posts = append(s.posts[:i], s.posts[i+1:]...)
			return nil
		}
	}
	return contract.NotFound("la noticia no existe")
}

func (s *stubRepo) ListPublished(_ context.Context, f news.ListFilter) ([]domainnews.NewsPost, int, error) {
	out := make([]domainnews.NewsPost, 0, len(s.posts))
	for _, p := range s.posts {
		if p.IsPublished {
			out = append(out, p)
		}
	}
	return out, len(out), nil
}

func (s *stubRepo) TournamentIDBySlug(_ context.Context, slug string) (string, error) {
	return "tor-1", nil
}

// stubHomeRepo implementa el puerto del agregado de portada.
type stubHomeRepo struct{}

func (stubHomeRepo) LiveMatches(context.Context, int) ([]public.LiveMatch, error) {
	started := time.Date(2026, 12, 3, 20, 7, 0, 0, time.UTC)
	return []public.LiveMatch{
		{
			MatchID:            "m1",
			TournamentID:       "tor-1",
			TournamentSlug:     "copa-2026",
			TournamentName:     "Copa 2026",
			HomeTeam:           public.TeamRef{ID: "t1", Name: "Los Olivos", Urbanization: "Olivos", ColorHex: "#10b981"},
			AwayTeam:           public.TeamRef{ID: "t2", Name: "Pinar", Urbanization: "Pinar", ColorHex: "#ef4444"},
			HomeScore:          2,
			AwayScore:          1,
			ClockPeriod:        1,
			ClockIsRunning:     true,
			ClockStartedAtUTC:  &started,
			ClockAccumulatedMS: 0,
		},
	}, nil
}

func (stubHomeRepo) ActiveTournaments(context.Context, int) ([]public.ActiveTournament, error) {
	return []public.ActiveTournament{
		{
			ID:                      "tor-1",
			Slug:                    "copa-2026",
			Name:                    "Copa Inter-Urb 2026",
			Status:                  "IN_PROGRESS",
			MaxTeams:                8,
			RegisteredTeams:         4,
			RegistrationDeadlineUTC: time.Date(2026, 12, 10, 23, 59, 0, 0, time.UTC),
		},
	}, nil
}

func (stubHomeRepo) LatestPublishedNews(context.Context, int) ([]public.NewsItem, error) {
	return []public.NewsItem{
		{
			ID:             "n1",
			Title:          "Reglamento de faltas",
			Slug:           "reglamento-faltas",
			Category:       "DISCIPLINA",
			Summary:        "Normativa",
			IsPinned:       true,
			PublishedAtUTC: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC),
		},
	}, nil
}

// noopCache evita depender de Redis en los tests HTTP.
type noopCache struct{}

func (noopCache) Get(context.Context, string) ([]byte, error)    { return nil, nil }
func (noopCache) Set(context.Context, string, []byte, int) error { return nil }
func (noopCache) Delete(context.Context, string) error           { return nil }
func (noopCache) DeletePrefix(context.Context, string) error     { return nil }

// noopPublisher registra eventos sin publicar nada.
type noopPublisher struct{ events []events.Event }

func (p *noopPublisher) Publish(ev events.Event) { p.events = append(p.events, ev) }

func newTestHandler() (*Handler, *stubRepo) {
	repo := &stubRepo{}
	clk := clock.NewFake(time.Date(2026, 12, 3, 20, 15, 30, 0, time.UTC))
	newsSvc := news.NewService(repo, clk, &noopPublisher{})
	publicSvc := public.NewService(stubHomeRepo{}, noopCache{}, clk)
	return NewHandler(Deps{News: newsSvc, Public: publicSvc}), repo
}

func TestHomeDevuelveLasTresSecciones(t *testing.T) {
	h, _ := newTestHandler()

	r := httptest.NewRequest(http.MethodGet, "/api/v1/home", nil)
	w := httptest.NewRecorder()
	h.Home(w, r)

	require.Equal(t, http.StatusOK, w.Code)

	var env struct {
		Data struct {
			LiveMatches []struct {
				MatchID   string `json:"matchId"`
				HomeScore int    `json:"homeScore"`
				AwayScore int    `json:"awayScore"`
				Clock     struct {
					Display string `json:"display"`
					Minute  int    `json:"minute"`
				} `json:"clock"`
				ScoreLabel string `json:"scoreLabel"`
			} `json:"liveMatches"`
			Tournaments []struct {
				Slug        string `json:"slug"`
				StatusLabel string `json:"statusLabel"`
				FreeSlots   int    `json:"freeSlots"`
			} `json:"tournaments"`
			News []struct {
				ID       string `json:"id"`
				Category string `json:"category"`
				IsPinned bool   `json:"isPinned"`
			} `json:"news"`
			GeneratedAtUTC time.Time `json:"generatedAtUtc"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))

	require.Len(t, env.Data.LiveMatches, 1)
	assert.Equal(t, "m1", env.Data.LiveMatches[0].MatchID)
	assert.Equal(t, 2, env.Data.LiveMatches[0].HomeScore)
	assert.Equal(t, "08:30", env.Data.LiveMatches[0].Clock.Display)
	assert.Contains(t, env.Data.LiveMatches[0].ScoreLabel, "Los Olivos 2 - 1 Pinar")

	require.Len(t, env.Data.Tournaments, 1)
	assert.Equal(t, "copa-2026", env.Data.Tournaments[0].Slug)
	assert.Equal(t, "EN CURSO", env.Data.Tournaments[0].StatusLabel)
	assert.Equal(t, 4, env.Data.Tournaments[0].FreeSlots)

	require.Len(t, env.Data.News, 1)
	assert.Equal(t, "n1", env.Data.News[0].ID)
	assert.Equal(t, "DISCIPLINA", env.Data.News[0].Category)
	assert.True(t, env.Data.News[0].IsPinned)
}

func TestTimeDevuelveElTimestampAutoritativo(t *testing.T) {
	h, _ := newTestHandler()

	r := httptest.NewRequest(http.MethodGet, "/api/v1/time", nil)
	w := httptest.NewRecorder()
	h.Time(w, r)

	require.Equal(t, http.StatusOK, w.Code)

	var env struct {
		Data struct {
			ServerTimeUTC time.Time `json:"server_time_utc"`
			UnixMS        int64     `json:"unix_ms"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))

	assert.Equal(t, time.Date(2026, 12, 3, 20, 15, 30, 0, time.UTC), env.Data.ServerTimeUTC.UTC())
	assert.Equal(t, env.Data.ServerTimeUTC.UnixMilli(), env.Data.UnixMS)
}

func TestListNewsDevuelveMetaPage(t *testing.T) {
	h, repo := newTestHandler()
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	repo.posts = []domainnews.NewsPost{
		{
			ID: "n1", Slug: "a", Title: "A", Category: domainnews.CategoryAviso,
			Summary: "s", BodyMD: "b", IsPublished: true, PublishedAtUTC: &now,
		},
	}

	r := httptest.NewRequest(http.MethodGet, "/api/v1/news?limit=5&offset=0", nil)
	w := httptest.NewRecorder()
	h.ListNews(w, r)

	require.Equal(t, http.StatusOK, w.Code)

	var env struct {
		Data []NewsResponse `json:"data"`
		Meta struct {
			Page struct {
				Limit  int `json:"limit"`
				Offset int `json:"offset"`
				Total  int `json:"total"`
			} `json:"page"`
		} `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))

	require.Len(t, env.Data, 1)
	assert.Equal(t, "a", env.Data[0].Slug)
	assert.Equal(t, 5, env.Meta.Page.Limit)
	assert.Equal(t, 0, env.Meta.Page.Offset)
	assert.Equal(t, 1, env.Meta.Page.Total)
}

func TestCreateNewsDevuelve201(t *testing.T) {
	h, _ := newTestHandler()

	body := `{"title":"Cambio de horario","category":"AVISO","summary":"s","bodyMd":"b"}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/news", strings.NewReader(body))
	r = r.WithContext(ports.WithPrincipal(r.Context(), contract.Principal{
		UserID: "u1", Role: contract.RoleAdmin,
	}))
	w := httptest.NewRecorder()
	h.CreateNews(w, r)

	require.Equal(t, http.StatusCreated, w.Code)

	var env struct {
		Data NewsResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, "cambio-de-horario", env.Data.Slug)
	assert.Equal(t, "AVISO", env.Data.Category)
}

func TestCreateNewsConCategoriaInvalidaDevuelve400(t *testing.T) {
	h, _ := newTestHandler()

	body := `{"title":"t","category":"OTRA","summary":"s","bodyMd":"b"}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/news", strings.NewReader(body))
	r = r.WithContext(ports.WithPrincipal(r.Context(), contract.Principal{
		UserID: "u1", Role: contract.RoleAdmin,
	}))
	w := httptest.NewRecorder()
	h.CreateNews(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)

	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, "VALIDATION_ERROR", env.Error.Code)
}

func TestDeleteNewsDevuelve204(t *testing.T) {
	h, repo := newTestHandler()
	repo.posts = []domainnews.NewsPost{{ID: "n1", Slug: "a", Title: "A"}}

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/news/n1", nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("newsId", "n1")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	h.DeleteNews(w, r)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestUpdateNewsDevuelve200(t *testing.T) {
	h, repo := newTestHandler()
	repo.posts = []domainnews.NewsPost{{
		ID: "n1", Slug: "a", Title: "A", Category: domainnews.CategoryAviso,
		Summary: "s", BodyMD: "b",
	}}

	body := `{"title":"Nuevo titulo","isPinned":true}`
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/news/n1", strings.NewReader(body))
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("newsId", "n1")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))

	h.UpdateNews(w, r)
	require.Equal(t, http.StatusOK, w.Code)

	var env struct {
		Data NewsResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, "Nuevo titulo", env.Data.Title)
	assert.True(t, env.Data.IsPinned)
}

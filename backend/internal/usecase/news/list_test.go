package news

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
)

func publishedPost(id, slug string, category domainnews.Category, pinned bool, at time.Time, tournamentID *string) domainnews.NewsPost {
	post := domainnews.NewsPost{
		ID:             id,
		Slug:           slug,
		Title:          "Titulo " + id,
		Category:       category,
		Summary:        "Resumen",
		BodyMD:         "Cuerpo",
		IsPinned:       pinned,
		IsPublished:    true,
		PublishedAtUTC: &at,
		TournamentID:   tournamentID,
	}
	return post
}

func TestListPublishedOrdenaPorPinnedYFecha(t *testing.T) {
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	old := base
	recent := base.Add(48 * time.Hour)
	newest := base.Add(72 * time.Hour)

	repo := newFakeRepo(
		publishedPost("n1", "antigua", domainnews.CategoryAviso, false, old, nil),
		publishedPost("n2", "fijada-vieja", domainnews.CategoryAviso, true, old, nil),
		publishedPost("n3", "reciente", domainnews.CategoryAviso, false, recent, nil),
		publishedPost("n4", "fijada-nueva", domainnews.CategoryAviso, true, newest, nil),
	)

	svc := newService(repo, testClock(), &fakePublisher{})

	items, total, err := svc.ListPublished(context.Background(), ListFilter{})
	require.NoError(t, err)
	assert.Equal(t, 4, total)
	require.Len(t, items, 4)

	assert.Equal(t, "n4", items[0].ID, "las fijadas van primero, y entre ellas la mas nueva")
	assert.Equal(t, "n2", items[1].ID)
	assert.Equal(t, "n3", items[2].ID, "entre las no fijadas va la mas reciente")
	assert.Equal(t, "n1", items[3].ID)
}

func TestListPublishedFiltraPorCategoria(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	repo := newFakeRepo(
		publishedPost("n1", "aviso", domainnews.CategoryAviso, false, at, nil),
		publishedPost("n2", "torneo", domainnews.CategoryTorneo, false, at, nil),
		publishedPost("n3", "disciplina", domainnews.CategoryDisciplina, false, at, nil),
	)

	svc := newService(repo, testClock(), &fakePublisher{})

	items, total, err := svc.ListPublished(context.Background(), ListFilter{Category: "DISCIPLINA"})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, items, 1)
	assert.Equal(t, "n3", items[0].ID)
}

func TestListPublishedRechazaCategoriaInvalida(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	_, _, err := svc.ListPublished(context.Background(), ListFilter{Category: "OTRA"})
	require.Error(t, err)
	assert.Equal(t, "VALIDATION_ERROR", assertAppError(t, err).Code)
}

func TestListPublishedFiltraPorTorneoIncluyendoGlobales(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	other := "tor-2"

	repo := newFakeRepo(
		publishedPost("n1", "del-torneo", domainnews.CategoryAviso, false, at, nil),
		publishedPost("n2", "global", domainnews.CategoryAviso, false, at, nil),
		publishedPost("n3", "de-otro", domainnews.CategoryAviso, false, at, &other),
	)
	repo.tournaments["copa-2026"] = "tor-1"

	// "n1" se crea global pero luego se asigna al torneo en el fake.
	repo.posts[0].TournamentID = strPtr("tor-1")

	svc := newService(repo, testClock(), &fakePublisher{})

	items, total, err := svc.ListPublished(context.Background(), ListFilter{TournamentSlug: "copa-2026"})
	require.NoError(t, err)
	assert.Equal(t, 2, total, "el filtro del torneo incluye las noticias globales")
	require.Len(t, items, 2)

	ids := []string{items[0].ID, items[1].ID}
	assert.Contains(t, ids, "n1")
	assert.Contains(t, ids, "n2")
	assert.NotContains(t, ids, "n3")
}

func TestListPublishedPagina(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	repo := newFakeRepo(
		publishedPost("n1", "a", domainnews.CategoryAviso, false, at, nil),
		publishedPost("n2", "b", domainnews.CategoryAviso, false, at.Add(time.Hour), nil),
		publishedPost("n3", "c", domainnews.CategoryAviso, false, at.Add(2*time.Hour), nil),
	)

	svc := newService(repo, testClock(), &fakePublisher{})

	items, total, err := svc.ListPublished(context.Background(), ListFilter{Limit: 2, Offset: 1})
	require.NoError(t, err)
	assert.Equal(t, 3, total, "el total refleja todas las coincidencias, no la pagina")
	require.Len(t, items, 2)
	assert.Equal(t, "n2", items[0].ID)
	assert.Equal(t, "n1", items[1].ID)
}

func TestListPublishedExcluyeBorradores(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	draft := draftPost("n2", "borrador")

	repo := newFakeRepo(
		publishedPost("n1", "publicada", domainnews.CategoryAviso, false, at, nil),
		draft,
	)

	svc := newService(repo, testClock(), &fakePublisher{})

	items, total, err := svc.ListPublished(context.Background(), ListFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, items, 1)
	assert.Equal(t, "n1", items[0].ID)
}

func TestListFilterNormalize(t *testing.T) {
	f := ListFilter{Category: " aviso ", Limit: 500, Offset: -3}.Normalize()
	assert.Equal(t, "AVISO", f.Category)
	assert.Equal(t, MaxLimit, f.Limit)
	assert.Equal(t, 0, f.Offset)

	f = ListFilter{}.Normalize()
	assert.Equal(t, DefaultLimit, f.Limit)
	assert.Equal(t, 0, f.Offset)
}

func TestPageMeta(t *testing.T) {
	meta := PageMeta(ListFilter{Limit: 10, Offset: 20}, 55)
	require.NotNil(t, meta.Page)
	assert.Equal(t, 10, meta.Page.Limit)
	assert.Equal(t, 20, meta.Page.Offset)
	assert.Equal(t, 55, meta.Page.Total)
}

// strPtr devuelve un puntero a string.
func strPtr(s string) *string { return &s }

package news

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

func draftPost(id, slug string) domainnews.NewsPost {
	return domainnews.NewsPost{
		ID:       id,
		Slug:     slug,
		Title:    "Titulo " + id,
		Category: domainnews.CategoryAviso,
		Summary:  "Resumen",
		BodyMD:   "Cuerpo",
	}
}

func TestPublishFijaPublishedAt(t *testing.T) {
	clk := testClock()
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	pub := &fakePublisher{}
	svc := newService(repo, clk, pub)

	published, err := svc.Publish(context.Background(), "n1")
	require.NoError(t, err)
	assert.True(t, published.IsPublished)
	require.NotNil(t, published.PublishedAtUTC)
	assert.Equal(t, clk.NowUTC(), *published.PublishedAtUTC)
	assert.Nil(t, published.CheckPublishInvariant())

	require.Len(t, pub.events, 1)
	assert.Equal(t, events.TypeNewsPublished, pub.events[0].Type)
	assert.Equal(t, events.TopicNews, pub.events[0].Topic)
	assert.Equal(t, "n1", pub.events[0].Payload["news_id"])
}

func TestUnpublishDejaPublishedAtNil(t *testing.T) {
	clk := testClock()
	post := draftPost("n1", "aviso-1")
	post.IsPublished = true
	now := clk.NowUTC()
	post.PublishedAtUTC = &now

	repo := newFakeRepo(post)
	svc := newService(repo, clk, &fakePublisher{})

	unpublished, err := svc.Unpublish(context.Background(), "n1")
	require.NoError(t, err)
	assert.False(t, unpublished.IsPublished)
	assert.Nil(t, unpublished.PublishedAtUTC)
	assert.Nil(t, unpublished.CheckPublishInvariant())
}

func TestPublicarNoCambiaLaFechaOriginal(t *testing.T) {
	clk := testClock()
	post := draftPost("n1", "aviso-1")
	post.IsPublished = true
	original := clk.NowUTC().Add(-48 * time.Hour)
	post.PublishedAtUTC = &original

	repo := newFakeRepo(post)
	svc := newService(repo, clk, &fakePublisher{})

	published, err := svc.Publish(context.Background(), "n1")
	require.NoError(t, err)
	require.NotNil(t, published.PublishedAtUTC)
	assert.Equal(t, original, *published.PublishedAtUTC)
}

func TestPublicarNoticiaDeTorneoEmiteTournamentUpdated(t *testing.T) {
	clk := testClock()
	post := draftPost("n1", "aviso-1")
	tid := "tor-1"
	post.TournamentID = &tid

	repo := newFakeRepo(post)
	pub := &fakePublisher{}
	svc := newService(repo, clk, pub)

	_, err := svc.Publish(context.Background(), "n1")
	require.NoError(t, err)

	require.Len(t, pub.events, 2)
	assert.Equal(t, events.TypeNewsPublished, pub.events[0].Type)
	assert.Equal(t, events.TypeTournamentUpdated, pub.events[1].Type)
	assert.Equal(t, "tor-1", pub.events[1].TournamentID)
}

func TestPublicarNoticiaGlobalNoEmiteTournamentUpdated(t *testing.T) {
	clk := testClock()
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	pub := &fakePublisher{}
	svc := newService(repo, clk, pub)

	_, err := svc.Publish(context.Background(), "n1")
	require.NoError(t, err)

	require.Len(t, pub.events, 1)
	assert.Equal(t, events.TypeNewsPublished, pub.events[0].Type)
}

func TestPublicarNoticiaInexistente(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	_, err := svc.Publish(context.Background(), "no-existe")
	require.Error(t, err)
	assert.Equal(t, "NOT_FOUND", assertAppError(t, err).Code)
}

func TestUpdatePublicaYDespublica(t *testing.T) {
	clk := testClock()
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	pub := &fakePublisher{}
	svc := newService(repo, clk, pub)

	published := true
	updated, err := svc.Update(context.Background(), "n1", UpdateInput{IsPublished: &published})
	require.NoError(t, err)
	assert.True(t, updated.IsPublished)
	require.NotNil(t, updated.PublishedAtUTC)
	assert.Equal(t, clk.NowUTC(), *updated.PublishedAtUTC)
	require.Len(t, pub.events, 1)

	published = false
	updated, err = svc.Update(context.Background(), "n1", UpdateInput{IsPublished: &published})
	require.NoError(t, err)
	assert.False(t, updated.IsPublished)
	assert.Nil(t, updated.PublishedAtUTC)
	assert.Nil(t, updated.CheckPublishInvariant())
}

func TestUpdateEditaCampos(t *testing.T) {
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	svc := newService(repo, testClock(), &fakePublisher{})

	title := "Nuevo titulo"
	pinned := true
	category := "TORNEO"

	updated, err := svc.Update(context.Background(), "n1", UpdateInput{
		Title:    &title,
		IsPinned: &pinned,
		Category: &category,
	})
	require.NoError(t, err)
	assert.Equal(t, "Nuevo titulo", updated.Title)
	assert.True(t, updated.IsPinned)
	assert.Equal(t, domainnews.CategoryTorneo, updated.Category)
}

func TestUpdateRechazaCategoriaInvalida(t *testing.T) {
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	svc := newService(repo, testClock(), &fakePublisher{})

	category := "OTRA"
	_, err := svc.Update(context.Background(), "n1", UpdateInput{Category: &category})
	require.Error(t, err)
	assert.Equal(t, "VALIDATION_ERROR", assertAppError(t, err).Code)
}

func TestDeleteEliminaLaNoticia(t *testing.T) {
	repo := newFakeRepo(draftPost("n1", "aviso-1"))
	svc := newService(repo, testClock(), &fakePublisher{})

	require.NoError(t, svc.Delete(context.Background(), "n1"))
	assert.Equal(t, []string{"n1"}, repo.deleted)
}

func TestDeleteNoticiaInexistente(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	err := svc.Delete(context.Background(), "no-existe")
	require.Error(t, err)
	assert.Equal(t, "NOT_FOUND", assertAppError(t, err).Code)
}

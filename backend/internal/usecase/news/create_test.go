package news

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
)

func testClock() *clock.Fake {
	return clock.NewFake(time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC))
}

// fakePublisher registra los eventos publicados.
type fakePublisher struct {
	events []events.Event
}

func (p *fakePublisher) Publish(ev events.Event) {
	p.events = append(p.events, ev)
}

func newService(repo Repository, clk clock.Clock, pub *fakePublisher) *Service {
	return NewService(repo, clk, pub)
}

func TestCreateValidaCamposObligatorios(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	cases := []struct {
		name string
		in   CreateInput
	}{
		{"sin titulo", CreateInput{Category: "AVISO", Summary: "s", BodyMD: "b"}},
		{"sin resumen", CreateInput{Title: "t", Category: "AVISO", BodyMD: "b"}},
		{"sin cuerpo", CreateInput{Title: "t", Category: "AVISO", Summary: "s"}},
		{"categoria invalida", CreateInput{Title: "t", Category: "OTRA", Summary: "s", BodyMD: "b"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.in)
			require.Error(t, err)
			ae := assertAppError(t, err)
			assert.Equal(t, "VALIDATION_ERROR", ae.Code)
		})
	}
}

func TestCreateNormalizaElSlugDesdeElTitulo(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, testClock(), &fakePublisher{})

	created, err := svc.Create(context.Background(), CreateInput{
		Title:    "Cambio de Horario por Lluvia",
		Category: "AVISO",
		Summary:  "Jornada 2 se reprograma",
		BodyMD:   "Detalle...",
	})
	require.NoError(t, err)
	assert.Equal(t, "cambio-de-horario-por-lluvia", created.Slug)
	assert.Equal(t, domainnews.CategoryAviso, created.Category)
	assert.False(t, created.IsPublished)
	assert.Nil(t, created.PublishedAtUTC)
	assert.Nil(t, created.TournamentID)
}

func TestCreateUsaElSlugEnviado(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	created, err := svc.Create(context.Background(), CreateInput{
		Title:    "Reglamento",
		Slug:     "  Reglamento  Oficial  ",
		Category: "TORNEO",
		Summary:  "s",
		BodyMD:   "b",
	})
	require.NoError(t, err)
	assert.Equal(t, "reglamento-oficial", created.Slug)
}

func TestCreateConTorneoResuelveElSlug(t *testing.T) {
	repo := newFakeRepo()
	repo.tournaments["copa-2026"] = "tor-1"
	svc := newService(repo, testClock(), &fakePublisher{})

	created, err := svc.Create(context.Background(), CreateInput{
		Title:          "Jornada 1",
		Category:       "TORNEO",
		Summary:        "s",
		BodyMD:         "b",
		TournamentSlug: "copa-2026",
	})
	require.NoError(t, err)
	require.NotNil(t, created.TournamentID)
	assert.Equal(t, "tor-1", *created.TournamentID)
}

func TestCreateConTorneoInexistenteFalla(t *testing.T) {
	svc := newService(newFakeRepo(), testClock(), &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Title:          "Noticia de torneo",
		Category:       "TORNEO",
		Summary:        "s",
		BodyMD:         "b",
		TournamentSlug: "no-existe",
	})
	require.Error(t, err)
	assert.Equal(t, "NOT_FOUND", assertAppError(t, err).Code)
}

func TestCreateConIsPublishedPublicaInmediatamente(t *testing.T) {
	clk := testClock()
	pub := &fakePublisher{}
	svc := newService(newFakeRepo(), clk, pub)

	created, err := svc.Create(context.Background(), CreateInput{
		Title:       "Ya publicado",
		Category:    "AVISO",
		Summary:     "s",
		BodyMD:      "b",
		IsPublished: true,
	})
	require.NoError(t, err)
	assert.True(t, created.IsPublished)
	require.NotNil(t, created.PublishedAtUTC)
	assert.Equal(t, clk.NowUTC(), *created.PublishedAtUTC)

	require.Len(t, pub.events, 1)
	assert.Equal(t, events.TypeNewsPublished, pub.events[0].Type)
	assert.Equal(t, events.TopicNews, pub.events[0].Topic)
}

func TestCreateNoPublicaNiEmiteEventos(t *testing.T) {
	pub := &fakePublisher{}
	svc := newService(newFakeRepo(), testClock(), pub)

	_, err := svc.Create(context.Background(), CreateInput{
		Title:    "Borrador",
		Category: "AVISO",
		Summary:  "s",
		BodyMD:   "b",
	})
	require.NoError(t, err)
	assert.Empty(t, pub.events)
}

// assertAppError extrae el *contract.AppError del error.
func assertAppError(t *testing.T, err error) *contract.AppError {
	t.Helper()
	ae := contract.AsAppError(err)
	require.NotNil(t, ae)
	return ae
}

func TestCreateConSlugDuplicadoFalla(t *testing.T) {
	repo := newFakeRepo(draftPost("n1", "aviso-duplicado"))
	svc := newService(repo, testClock(), &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Title:    "Aviso duplicado",
		Slug:     "aviso-duplicado",
		Category: "AVISO",
		Summary:  "s",
		BodyMD:   "b",
	})
	require.Error(t, err)
	assert.Equal(t, "CONFLICT", assertAppError(t, err).Code)
}

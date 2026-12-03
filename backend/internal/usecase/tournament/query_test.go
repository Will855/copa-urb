package tournament

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

func TestGetByID(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	got, err := svc.GetByID(context.Background(), torneoBase().ID)
	require.NoError(t, err)
	assert.Equal(t, "copa-2026", got.Slug)
}

func TestGetByIDInexistente(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.GetByID(context.Background(), "no-existe")
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

func TestGetBySlug(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	got, err := svc.GetBySlug(context.Background(), "copa-2026")
	require.NoError(t, err)
	assert.Equal(t, torneoBase().ID, got.ID)
}

func TestGetBySlugInexistente(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.GetBySlug(context.Background(), "no-existe")
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

func TestListFiltraPorEstado(t *testing.T) {
	t.Parallel()

	draft := torneoBase()
	draft.ID = "33333333-3333-3333-3333-333333333333"
	draft.Slug = "borrador"
	draft.Status = domain.StatusDraft

	repo := newFakeRepo(torneoBase(), draft)
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	status := domain.StatusDraft
	items, err := svc.List(context.Background(), ListFilter{Status: &status})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "borrador", items[0].Slug)
}

func TestListSinFiltroDevuelveTodos(t *testing.T) {
	t.Parallel()

	draft := torneoBase()
	draft.ID = "33333333-3333-3333-3333-333333333333"
	draft.Slug = "borrador"

	repo := newFakeRepo(torneoBase(), draft)
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	items, err := svc.List(context.Background(), ListFilter{})
	require.NoError(t, err)
	assert.Len(t, items, 2)
}

func TestListActive(t *testing.T) {
	t.Parallel()

	draft := torneoBase()
	draft.ID = "33333333-3333-3333-3333-333333333333"
	draft.Slug = "borrador"
	draft.Status = domain.StatusDraft

	repo := newFakeRepo(torneoBase(), draft)
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	items, err := svc.ListActive(context.Background(), 10)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, domain.StatusOpen, items[0].Status)
}

func TestListActiveUsaLimitePorDefecto(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	items, err := svc.ListActive(context.Background(), 0)
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestChangeStatusTransicionValida(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	updated, err := svc.ChangeStatus(context.Background(), torneoBase().ID, domain.StatusInProgress)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInProgress, updated.Status)
	assert.Equal(t, 1, repo.updated)
}

func TestChangeStatusTransicionInvalida(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.ChangeStatus(context.Background(), torneoBase().ID, domain.StatusFinished)
	require.NotNil(t, err)
	assert.Equal(t, contract.ErrInvalidState, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.updated)
}

func TestChangeStatusMismoEstadoEsIdempotente(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	updated, err := svc.ChangeStatus(context.Background(), torneoBase().ID, domain.StatusOpen)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusOpen, updated.Status)
	assert.Equal(t, 0, repo.updated)
}

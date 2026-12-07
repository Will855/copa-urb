package tournament

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	uc "github.com/copaurb/futsalpro/backend/internal/usecase/tournament"
)

// These tests hit a real PostgreSQL. They only run when DATABASE_URL points
// to a database with the schema applied; otherwise they are skipped.
//
//	go test ./internal/adapters/postgres/tournament/... -run Integration \
//	    -count=1 \
//	    -args
//
// with DATABASE_URL=postgres://user:pass@host:5432/db.
func newRepoIntegration(t *testing.T) (*Repository, *pgxpool.Pool, context.Context) {
	t.Helper()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL no definido: se omite la prueba de integracion")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	require.NoError(t, err)

	// Si el esquema no esta aplicado la prueba no puede correr.
	var existe bool
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'tournaments')",
	).Scan(&existe))
	if !existe {
		pool.Close()
		t.Skip("la tabla tournaments no existe: se omite la prueba de integracion")
	}

	return NewRepository(postgres.NewTxManager(pool)), pool, ctx
}

// torneoTemporal arma una entidad valida con el slug indicado.
func torneoTemporal(slug string, status domain.Status) *domain.Tournament {
	return &domain.Tournament{
		Slug:                    slug,
		Name:                    "Torneo Temporal " + slug,
		Status:                  status,
		MaxTeams:                8,
		MinPlayers:              5,
		MaxPlayers:              12,
		RegistrationDeadlineUTC: time.Now().UTC().Add(48 * time.Hour),
		HalfDurationMinutes:     15,
		ClockType:               domain.ClockTypeStoppage,
		TimeoutsPerHalf:         1,
		AccumulatedFoulsLimit:   5,
		YellowCardsSuspension:   2,
		RedCardPenaltyMinutes:   2,
		Tiebreakers:             []string{"GOAL_DIFF", "GOALS_FOR", "HEAD_TO_HEAD", "FAIR_PLAY"},
	}
}

func TestIntegrationCRUDTorneo(t *testing.T) {
	repo, pool, ctx := newRepoIntegration(t)
	defer pool.Close()

	slug := "integration-" + time.Now().Format("150405.000000")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM tournaments WHERE slug LIKE 'integration-%'")
	})

	created, err := repo.Create(ctx, torneoTemporal(slug, domain.StatusDraft))
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	assert.Equal(t, slug, created.Slug)
	assert.Equal(t, domain.StatusDraft, created.Status)
	assert.Equal(t, domain.ClockTypeStoppage, created.ClockType)
	assert.Equal(t, []string{"GOAL_DIFF", "GOALS_FOR", "HEAD_TO_HEAD", "FAIR_PLAY"}, created.Tiebreakers)
	assert.False(t, created.CreatedAtUTC.IsZero())

	porSlug, err := repo.GetBySlug(ctx, slug)
	require.NoError(t, err)
	require.NotNil(t, porSlug)
	assert.Equal(t, created.ID, porSlug.ID)

	porID, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, porID)
	assert.Equal(t, slug, porSlug.Slug)
	assert.Equal(t, slug, porID.Slug)

	// El slug duplicado se traduce a conflicto.
	_, err = repo.Create(ctx, torneoTemporal(slug, domain.StatusDraft))
	require.Error(t, err)
	assert.Equal(t, contract.ErrConflict, contract.AsAppError(err).Code)

	// La actualizacion devuelve la fila ya persistida.
	porID.MaxPlayers = 10
	porID.Name = "Torneo Temporal editado"
	actualizado, err := repo.Update(ctx, porID)
	require.NoError(t, err)
	assert.Equal(t, 10, actualizado.MaxPlayers)
	assert.Equal(t, "Torneo Temporal editado", actualizado.Name)

	// Una regla que viola el CHECK del esquema se traduce a validacion.
	porID.MaxTeams = 1
	_, err = repo.Update(ctx, porID)
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestIntegrationListYListActive(t *testing.T) {
	repo, pool, ctx := newRepoIntegration(t)
	defer pool.Close()

	prefijo := "integration-list-" + time.Now().Format("150405.000000")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM tournaments WHERE slug LIKE 'integration-list-%'")
	})

	_, err := repo.Create(ctx, torneoTemporal(prefijo+"-draft", domain.StatusDraft))
	require.NoError(t, err)
	_, err = repo.Create(ctx, torneoTemporal(prefijo+"-open", domain.StatusOpen))
	require.NoError(t, err)

	estado := domain.StatusOpen
	porEstado, err := repo.List(ctx, uc.ListFilter{Status: &estado, Query: prefijo, Limit: 50})
	require.NoError(t, err)
	assert.Len(t, porEstado, 1)
	assert.Equal(t, domain.StatusOpen, porEstado[0].Status)

	porTexto, err := repo.List(ctx, uc.ListFilter{Query: prefijo, Limit: 50})
	require.NoError(t, err)
	assert.Len(t, porTexto, 2)

	activos, err := repo.ListActive(ctx, 100)
	require.NoError(t, err)
	for _, activo := range activos {
		assert.Contains(t, []domain.Status{domain.StatusOpen, domain.StatusInProgress}, activo.Status)
	}
}

func TestIntegrationErroresDeTraduccion(t *testing.T) {
	repo, pool, ctx := newRepoIntegration(t)
	defer pool.Close()

	// Identificador inexistente: nil, nil (lo tradujo el caso de uso).
	got, err := repo.GetByID(ctx, "11111111-1111-1111-1111-111111111111")
	assert.NoError(t, err)
	assert.Nil(t, got)

	// Identificador que no es UUID: error de validacion.
	_, err = repo.GetByID(ctx, "no-es-uuid")
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

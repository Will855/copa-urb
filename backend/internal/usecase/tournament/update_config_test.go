package tournament

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// torneoBase es el torneo de ejemplo de los tests.
func torneoBase() domain.Tournament {
	return domain.Tournament{
		ID:                      "11111111-1111-1111-1111-111111111111",
		Slug:                    "copa-2026",
		Name:                    "Copa 2026",
		Status:                  domain.StatusOpen,
		MaxTeams:                8,
		MinPlayers:              5,
		MaxPlayers:              12,
		RegistrationDeadlineUTC: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
		HalfDurationMinutes:     15,
		ClockType:               domain.ClockTypeStoppage,
		TimeoutsPerHalf:         1,
		AccumulatedFoulsLimit:   5,
		YellowCardsSuspension:   2,
		RedCardPenaltyMinutes:   2,
		Tiebreakers:             domain.DefaultTiebreakersAsStrings(),
	}
}

// nuevoServicio arma el servicio con los fakes.
func nuevoServicio(repo Repository, roster RosterCounter, pub *fakePublisher) *Service {
	return New(Deps{
		Repo:      repo,
		Roster:    roster,
		Publisher: pub,
		Clock:     clock.NewFake(time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)),
	})
}

func TestUpdateConfigAplicaSoloLosCamposEnviados(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, &fakeRoster{count: 6}, pub)

	half := 20
	updated, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		HalfDurationMinutes: &half,
	})
	require.NoError(t, err)

	assert.Equal(t, 20, updated.HalfDurationMinutes)
	// El resto de la configuracion debe permanecer intacta.
	assert.Equal(t, 12, updated.MaxPlayers)
	assert.Equal(t, 5, updated.MinPlayers)
	assert.Equal(t, 1, updated.TimeoutsPerHalf)
	assert.Equal(t, domain.StatusOpen, updated.Status)
	assert.Equal(t, "copa-2026", updated.Slug)
	assert.Equal(t, 1, repo.updated)
}

func TestUpdateConfigMaxPlayersPorDebajoDeLaPlantillaFalla(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	roster := &fakeRoster{count: 9}
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, roster, pub)

	maxPlayers := 8
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		MaxPlayers: &maxPlayers,
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
	assert.Equal(t, 8, appErr.Details["maxPlayers"])
	assert.Equal(t, 9, appErr.Details["currentPlayers"])
	// No debe haberse escrito nada.
	assert.Equal(t, 0, repo.updated)
	assert.Empty(t, pub.events)
}

func TestUpdateConfigMaxPlayersIgualALaPlantillaSePermite(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	roster := &fakeRoster{count: 9}
	svc := nuevoServicio(repo, roster, &fakePublisher{})

	maxPlayers := 9
	updated, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		MaxPlayers: &maxPlayers,
	})

	require.NoError(t, err)
	assert.Equal(t, 9, updated.MaxPlayers)
	assert.Equal(t, 1, repo.updated)
}

func TestUpdateConfigConsultaElRosterSoloCuandoCambiaMaxPlayers(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	roster := &fakeRoster{count: 9}
	svc := nuevoServicio(repo, roster, &fakePublisher{})

	half := 20
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		HalfDurationMinutes: &half,
	})

	require.NoError(t, err)
	assert.Equal(t, 0, roster.called)
}

func TestUpdateConfigPropagaElFalloDelRoster(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	roster := &fakeRoster{err: errRepo}
	svc := nuevoServicio(repo, roster, &fakePublisher{})

	maxPlayers := 6
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		MaxPlayers: &maxPlayers,
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrInternal, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigRevalidaTodasLasReglas(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	// Bajar min_players por encima de max_players deja la configuracion incoherente.
	minPlayers := 20
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		MinPlayers: &minPlayers,
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
	assert.Contains(t, appErr.Details, "maxPlayers")
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigRechazaTiebreakersInvalidos(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	bad := []string{"GOAL_DIFF", "RANDOM"}
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Tiebreakers: &bad,
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigRechazaTiebreakersVacios(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	empty := []string{}
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Tiebreakers: &empty,
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestUpdateConfigRechazaTransicionDeEstadoInvalida(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	finished := domain.StatusFinished
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Status: &finished,
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrInvalidState, appErr.Code)
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigAceptaTransicionDeEstadoValida(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, pub)

	inProgress := domain.StatusInProgress
	updated, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Status: &inProgress,
	})

	require.NoError(t, err)
	assert.Equal(t, domain.StatusInProgress, updated.Status)
	require.Len(t, pub.events, 1)
	assert.Equal(t, events.TypeTournamentUpdated, pub.events[0].Type)
	assert.Equal(t, events.TopicTournament, pub.events[0].Topic)
}

func TestUpdateConfigSlugDuplicadoFalla(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	other := torneoBase()
	other.ID = "22222222-2222-2222-2222-222222222222"
	other.Slug = "otra-copa"
	repo.tournaments[other.ID] = other
	repo.bySlug[other.Slug] = other.ID

	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	slug := "otra-copa"
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Slug: &slug,
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, appErr.Code)
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigSlugInvalidoFalla(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	slug := "Copa Con Espacios"
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		Slug: &slug,
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestUpdateConfigTorneoInexistente(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	half := 20
	_, err := svc.UpdateConfig(context.Background(), "no-existe", ConfigPatch{
		HalfDurationMinutes: &half,
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

func TestUpdateConfigParcheVacioFalla(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.updated)
}

func TestUpdateConfigPublicaElEvento(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, pub)

	half := 25
	_, err := svc.UpdateConfig(context.Background(), torneoBase().ID, ConfigPatch{
		HalfDurationMinutes: &half,
	})
	require.NoError(t, err)

	require.Len(t, pub.events, 1)
	ev := pub.events[0]
	assert.Equal(t, events.TypeTournamentUpdated, ev.Type)
	assert.Equal(t, events.TopicTournament, ev.Topic)
	assert.Equal(t, torneoBase().ID, ev.TournamentID)
	assert.Equal(t, 25, ev.Payload["rules"].(map[string]any)["halfDurationMinutes"])
}

func TestUpdateConfigUsaElPrincipalParaNada(t *testing.T) {
	t.Parallel()

	// El contexto sin principal no debe romper la operacion.
	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{count: 0}, &fakePublisher{})

	ctx := ports.WithPrincipal(context.Background(), contract.Principal{
		UserID: "admin-1",
		Role:   contract.RoleAdmin,
	})

	half := 20
	updated, err := svc.UpdateConfig(ctx, torneoBase().ID, ConfigPatch{
		HalfDurationMinutes: &half,
	})

	require.NoError(t, err)
	assert.Equal(t, 20, updated.HalfDurationMinutes)
}

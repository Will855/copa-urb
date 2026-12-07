package tournament

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/tournament"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/events"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

func TestCreateAplicaLosDefaultsDeLasReglas(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, &fakeRoster{}, pub)

	created, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	assert.Equal(t, domain.MaxTeamsDefault, created.MaxTeams)
	assert.Equal(t, domain.MinPlayersDefault, created.MinPlayers)
	assert.Equal(t, domain.MaxPlayersDefault, created.MaxPlayers)
	assert.Equal(t, domain.HalfDurationDefault, created.HalfDurationMinutes)
	assert.Equal(t, domain.ClockTypeStoppage, created.ClockType)
	assert.Equal(t, domain.TimeoutsPerHalfDefault, created.TimeoutsPerHalf)
	assert.Equal(t, domain.AccumulatedFoulsLimitDefault, created.AccumulatedFoulsLimit)
	assert.Equal(t, domain.YellowCardsSuspensionDefault, created.YellowCardsSuspension)
	assert.Equal(t, domain.RedCardPenaltyMinutesDefault, created.RedCardPenaltyMinutes)
	assert.Equal(t, domain.DefaultTiebreakersAsStrings(), created.Tiebreakers)
	assert.Equal(t, domain.StatusDraft, created.Status)
	assert.Equal(t, 1, repo.created)
}

func TestCreateRechazaSlugInvalido(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "Copa Con Espacios",
		Name:                    "Copa",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.created)
}

func TestCreateRechazaSlugDuplicado(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo(torneoBase())
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-2026",
		Name:                    "Otra Copa",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, appErr.Code)
	assert.Equal(t, 0, repo.created)
}

func TestCreateRechazaNombreVacio(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestCreateRechazaFechaDeCierreVacia(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Slug: "copa-nueva",
		Name: "Copa Nueva",
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestCreateRechazaReglasInvalidas(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	maxTeams := 1
	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		MaxTeams:                &maxTeams,
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	appErr := contract.AsAppError(err)
	assert.Equal(t, contract.ErrValidation, appErr.Code)
	assert.Contains(t, appErr.Details, "maxTeams")
	assert.Equal(t, 0, repo.created)
}

func TestCreateRechazaTiebreakersInvalidos(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	bad := []string{"NOPE"}
	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		Tiebreakers:             &bad,
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
	assert.Equal(t, 0, repo.created)
}

func TestCreateGuardaElPrincipalComoCreador(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	ctx := ports.WithPrincipal(context.Background(), contract.Principal{
		UserID: "admin-uuid",
		Role:   contract.RoleAdmin,
	})

	created, err := svc.Create(ctx, CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	assert.Equal(t, "admin-uuid", created.CreatedByUserID)
}

func TestCreatePublicaElEvento(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	pub := &fakePublisher{}
	svc := nuevoServicio(repo, &fakeRoster{}, pub)

	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	require.Len(t, pub.events, 1)
	assert.Equal(t, events.TypeTournamentUpdated, pub.events[0].Type)
	assert.Equal(t, events.TopicTournament, pub.events[0].Topic)
}

func TestCreatePropagaElErrorDelRepositorio(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	repo.createErr = errRepo
	svc := nuevoServicio(repo, &fakeRoster{}, &fakePublisher{})

	_, err := svc.Create(context.Background(), CreateInput{
		Slug:                    "copa-nueva",
		Name:                    "Copa Nueva",
		RegistrationDeadlineUTC: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	require.NotNil(t, err)
	assert.Equal(t, contract.ErrInternal, contract.AsAppError(err).Code)
}

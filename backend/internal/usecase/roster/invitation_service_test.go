package roster

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// fakeInvitationRepo es una implementacion en memoria del puerto Repository.
type fakeInvitationRepo struct {
	invitations map[string]domain.Invitation // por id
	active      int
	createErr   error
	collisions  int
	created     int
	attempts    int
}

func newFakeInvitationRepo() *fakeInvitationRepo {
	return &fakeInvitationRepo{invitations: map[string]domain.Invitation{}}
}

func (f *fakeInvitationRepo) Create(_ context.Context, inv domain.Invitation) (domain.Invitation, error) {
	if f.createErr != nil {
		return domain.Invitation{}, f.createErr
	}
	f.attempts++
	if f.collisions > 0 {
		f.collisions--
		return domain.Invitation{}, domain.ErrTokenCollision
	}
	f.created++
	f.invitations[inv.ID] = inv
	return inv, nil
}

func (f *fakeInvitationRepo) GetByID(_ context.Context, id string) (domain.Invitation, error) {
	inv, ok := f.invitations[id]
	if !ok {
		return domain.Invitation{}, contract.NotFound("la invitacion no existe")
	}
	return inv, nil
}

func (f *fakeInvitationRepo) GetByToken(_ context.Context, token string) (domain.Invitation, error) {
	for _, inv := range f.invitations {
		if inv.Token == token {
			return inv, nil
		}
	}
	return domain.Invitation{}, contract.NotFound("la invitacion no existe")
}

func (f *fakeInvitationRepo) ListByTournament(_ context.Context, tournamentID string) ([]domain.Invitation, error) {
	out := make([]domain.Invitation, 0, len(f.invitations))
	for _, inv := range f.invitations {
		if inv.TournamentID == tournamentID {
			out = append(out, inv)
		}
	}
	return out, nil
}

func (f *fakeInvitationRepo) CountActive(_ context.Context, _ string) (int, error) {
	return f.active, nil
}

func (f *fakeInvitationRepo) Revoke(_ context.Context, id string) error {
	inv, ok := f.invitations[id]
	if !ok {
		return contract.NotFound("la invitacion no existe")
	}
	inv.Status = domain.InvitationRevoked
	f.invitations[id] = inv
	return nil
}

// fakeCapacity entrega un limite de equipos fijo.
type fakeCapacity struct {
	maxTeams int
	err      error
}

func (f *fakeCapacity) MaxTeams(_ context.Context, _ string) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	return f.maxTeams, nil
}

func TestGenerateToken_Success(t *testing.T) {
	repo := newFakeInvitationRepo()
	capacity := &fakeCapacity{maxTeams: 8}
	svc := NewService(repo, capacity, idgen.New(), clock.NewFake(time.Now()))

	inv, err := svc.GenerateToken(context.Background(), "torneo-1", "Los Bosques")
	require.NoError(t, err)

	assert.Equal(t, domain.InvitationAvailable, inv.Status)
	assert.Equal(t, "torneo-1", inv.TournamentID)
	assert.Equal(t, "Los Bosques", inv.Urbanization)
	assert.NoError(t, domain.ValidInvitationToken(inv.Token))
	assert.Contains(t, inv.Token, "INV-LOS-BOSQUES-")
}

func TestGenerateToken_TournamentFull(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.active = 8
	capacity := &fakeCapacity{maxTeams: 8}
	svc := NewService(repo, capacity, idgen.New(), clock.NewFake(time.Now()))

	_, err := svc.GenerateToken(context.Background(), "torneo-1", "Los Bosques")
	require.Error(t, err)

	ae := contract.AsAppError(err)
	assert.Equal(t, contract.ErrConflict, ae.Code)
	assert.Equal(t, 0, repo.created)
}

func TestGenerateToken_RetriesOnCollision(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.collisions = 1
	capacity := &fakeCapacity{maxTeams: 8}
	svc := NewService(repo, capacity, idgen.New(), clock.NewFake(time.Now()))

	_, err := svc.GenerateToken(context.Background(), "torneo-1", "Los Bosques")
	require.NoError(t, err)
	assert.Equal(t, 2, repo.attempts)
	assert.Equal(t, 1, repo.created)
}

func TestGenerateToken_InvalidUrbanization(t *testing.T) {
	repo := newFakeInvitationRepo()
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	_, err := svc.GenerateToken(context.Background(), "torneo-1", "  ")
	require.Error(t, err)
	assert.Equal(t, contract.ErrValidation, contract.AsAppError(err).Code)
}

func TestGenerateToken_PropagatesRepoError(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.createErr = errors.New("db caida")
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	_, err := svc.GenerateToken(context.Background(), "torneo-1", "Los Bosques")
	require.Error(t, err)
}

func TestListTokens(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.invitations["inv-1"] = domain.Invitation{ID: "inv-1", TournamentID: "torneo-1", Token: "INV-A-1A2B3C4D", Status: domain.InvitationAvailable}
	repo.invitations["inv-2"] = domain.Invitation{ID: "inv-2", TournamentID: "torneo-1", Token: "INV-B-1A2B3C4D", Status: domain.InvitationRedeemed}
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	list, err := svc.ListTokens(context.Background(), "torneo-1")
	require.NoError(t, err)
	require.Len(t, list, 2)

	statuses := map[string]domain.InvitationStatus{}
	for _, inv := range list {
		statuses[inv.ID] = inv.Status
	}
	assert.Equal(t, domain.InvitationAvailable, statuses["inv-1"])
	assert.Equal(t, domain.InvitationRedeemed, statuses["inv-2"])
}

func TestRevokeToken_Success(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.invitations["inv-1"] = domain.Invitation{ID: "inv-1", TournamentID: "torneo-1", Token: "INV-A-1A2B3C4D", Status: domain.InvitationAvailable}
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	require.NoError(t, svc.RevokeToken(context.Background(), "inv-1"))
	assert.Equal(t, domain.InvitationRevoked, repo.invitations["inv-1"].Status)
}

func TestRevokeToken_AlreadyRedeemed(t *testing.T) {
	repo := newFakeInvitationRepo()
	repo.invitations["inv-1"] = domain.Invitation{ID: "inv-1", TournamentID: "torneo-1", Token: "INV-A-1A2B3C4D", Status: domain.InvitationRedeemed}
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	err := svc.RevokeToken(context.Background(), "inv-1")
	require.Error(t, err)
	assert.Equal(t, contract.ErrConflict, contract.AsAppError(err).Code)
}

func TestRevokeToken_NotFound(t *testing.T) {
	repo := newFakeInvitationRepo()
	svc := NewService(repo, &fakeCapacity{maxTeams: 8}, idgen.New(), clock.NewFake(time.Now()))

	err := svc.RevokeToken(context.Background(), "no-existe")
	require.Error(t, err)
	assert.Equal(t, contract.ErrNotFound, contract.AsAppError(err).Code)
}

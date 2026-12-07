package captain

import (
	"context"
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// fakeRepo es una implementacion en memoria del puerto Repository.
type fakeRepo struct {
	invitations map[string]domain.Invitation // por token
	teams       map[string]domain.Team       // por id
	teamsByCode map[string]domain.Team       // por access code
	teamsByInv  map[string]domain.Team       // por token de invitacion
	players     map[string]domain.Player     // por id
	teamPlayers map[string][]string          // team id -> player ids

	// Errores inyectables por operacion.
	lockErr    error
	insertErr  error
	updateErr  error
	deleteErr  error
	countTeams int

	// Registro de llamadas para afirmar atomicidad.
	markRedeemedCalls int
	clearCaptainCalls int
	clearedTeams      []string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		invitations: map[string]domain.Invitation{},
		teams:       map[string]domain.Team{},
		teamsByCode: map[string]domain.Team{},
		teamsByInv:  map[string]domain.Team{},
		players:     map[string]domain.Player{},
		teamPlayers: map[string][]string{},
	}
}

func (f *fakeRepo) addInvitation(inv domain.Invitation) {
	f.invitations[inv.Token] = inv
}

func (f *fakeRepo) addTeam(team domain.Team) {
	f.teams[team.ID] = team
	f.teamsByCode[team.AccessCode] = team
	f.teamsByInv[team.InvitationID] = team
}

func (f *fakeRepo) addPlayer(p domain.Player) {
	f.players[p.ID] = p
	f.teamPlayers[p.TeamID] = append(f.teamPlayers[p.TeamID], p.ID)
}

func (f *fakeRepo) LockInvitationByToken(_ context.Context, token string) (domain.Invitation, error) {
	if f.lockErr != nil {
		return domain.Invitation{}, f.lockErr
	}
	inv, ok := f.invitations[token]
	if !ok {
		return domain.Invitation{}, contract.NotFound("la invitacion no existe")
	}
	return inv, nil
}

func (f *fakeRepo) MarkInvitationRedeemed(_ context.Context, id string, at time.Time) error {
	f.markRedeemedCalls++
	for token, inv := range f.invitations {
		if inv.ID == id {
			inv.Status = domain.InvitationRedeemed
			inv.RedeemedAtUTC = &at
			f.invitations[token] = inv
		}
	}
	return nil
}

func (f *fakeRepo) CountTeams(_ context.Context, _ string) (int, error) {
	return f.countTeams, nil
}

func (f *fakeRepo) InsertTeam(_ context.Context, team domain.Team) (domain.Team, error) {
	if f.insertErr != nil {
		return domain.Team{}, f.insertErr
	}
	f.addTeam(team)
	return team, nil
}

func (f *fakeRepo) InsertPlayer(_ context.Context, player domain.Player) (domain.Player, error) {
	if f.insertErr != nil {
		return domain.Player{}, f.insertErr
	}
	f.addPlayer(player)
	return player, nil
}

func (f *fakeRepo) FindTeamByAccessCode(_ context.Context, code string) (domain.Team, error) {
	team, ok := f.teamsByCode[code]
	if !ok {
		return domain.Team{}, domain.ErrNotFound
	}
	return team, nil
}

func (f *fakeRepo) FindTeamByID(_ context.Context, id string) (domain.Team, error) {
	team, ok := f.teams[id]
	if !ok {
		return domain.Team{}, domain.ErrNotFound
	}
	return team, nil
}

func (f *fakeRepo) FindTeamByInvitationToken(_ context.Context, token string) (domain.Team, error) {
	inv, ok := f.invitations[token]
	if !ok {
		return domain.Team{}, domain.ErrNotFound
	}
	team, ok := f.teamsByInv[inv.ID]
	if !ok {
		return domain.Team{}, domain.ErrNotFound
	}
	return team, nil
}

func (f *fakeRepo) ListPlayers(_ context.Context, teamID string) ([]domain.Player, error) {
	ids := f.teamPlayers[teamID]
	out := make([]domain.Player, 0, len(ids))
	for _, id := range ids {
		out = append(out, f.players[id])
	}
	return out, nil
}

func (f *fakeRepo) CountPlayers(_ context.Context, teamID string) (int, error) {
	return len(f.teamPlayers[teamID]), nil
}

func (f *fakeRepo) FindPlayerByID(_ context.Context, id string) (domain.Player, error) {
	p, ok := f.players[id]
	if !ok {
		return domain.Player{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) UpdatePlayer(_ context.Context, player domain.Player) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.players[player.ID] = player
	return nil
}

func (f *fakeRepo) DeletePlayer(_ context.Context, id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	player, ok := f.players[id]
	if !ok {
		return domain.ErrNotFound
	}
	delete(f.players, id)
	ids := f.teamPlayers[player.TeamID]
	for i, pid := range ids {
		if pid == id {
			f.teamPlayers[player.TeamID] = append(ids[:i], ids[i+1:]...)
			break
		}
	}
	return nil
}

func (f *fakeRepo) ClearCaptain(_ context.Context, teamID string) error {
	f.clearCaptainCalls++
	f.clearedTeams = append(f.clearedTeams, teamID)
	for _, id := range f.teamPlayers[teamID] {
		p := f.players[id]
		p.IsCaptain = false
		f.players[id] = p
	}
	return nil
}

// fakeTxManager ejecuta el callback sin transaccion real.
type fakeTxManager struct {
	calls int
}

func (f *fakeTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

// fakeRulesProvider entrega reglas fijas de torneo.
type fakeRulesProvider struct {
	rules Rules
	err   error
}

func (f *fakeRulesProvider) GetRules(_ context.Context, _ string) (Rules, error) {
	if f.err != nil {
		return Rules{}, f.err
	}
	return f.rules, nil
}

// fakeTokenIssuer emite un token de capitan ficticio.
type fakeTokenIssuer struct {
	token string
	err   error
}

func (f *fakeTokenIssuer) IssueCaptainToken(_ context.Context, _, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

// fakeHasher hashea el PIN de forma determinista (no es argon2id real).
type fakeHasher struct{}

func (fakeHasher) Hash(value string) (string, error) { return "hash:" + value, nil }

func (fakeHasher) Verify(hash, value string) bool { return hash == "hash:"+value }

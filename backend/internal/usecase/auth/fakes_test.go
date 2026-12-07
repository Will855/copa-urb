package auth

import (
	"context"
	"sync"
	"time"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// fakeRepo es un repositorio en memoria para probar los casos de uso sin
// base de datos.
//
// Registra los refresh tokens por hash y permite simular la revocacion.
type fakeRepo struct {
	mu sync.Mutex

	usersByEmail map[string]domainauth.User
	usersByID    map[string]domainauth.User
	tokensByHash map[string]domainauth.RefreshToken
	teamsByCode  map[string]domainauth.CaptainCredential
	teamsByToken map[string]domainauth.CaptainCredential

	// createErr fuerza un error en CreateRefreshToken.
	createErr error
	// findErr fuerza un error en FindRefreshTokenByHash.
	findErr error
}

// newFakeRepo crea el repositorio en memoria vacio.
func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		usersByEmail: map[string]domainauth.User{},
		usersByID:    map[string]domainauth.User{},
		tokensByHash: map[string]domainauth.RefreshToken{},
		teamsByCode:  map[string]domainauth.CaptainCredential{},
		teamsByToken: map[string]domainauth.CaptainCredential{},
	}
}

// withUser registra un usuario de staff.
func (r *fakeRepo) withUser(u domainauth.User) *fakeRepo {
	r.usersByEmail[u.Email] = u
	r.usersByID[u.ID] = u
	return r
}

// withTeam registra un equipo con su codigo de acceso.
func (r *fakeRepo) withTeam(c domainauth.CaptainCredential) *fakeRepo {
	r.teamsByCode[c.AccessCode] = c
	return r
}

// withTeamByInvitationToken registra un equipo indexado por el token de
// invitacion con el que se registro.
func (r *fakeRepo) withTeamByInvitationToken(token string, c domainauth.CaptainCredential) *fakeRepo {
	r.teamsByToken[token] = c
	return r
}

// FindUserByEmail implementa Repository.
func (r *fakeRepo) FindUserByEmail(ctx context.Context, email string) (domainauth.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByEmail[email]
	if !ok {
		return domainauth.User{}, contract.NotFound("usuario no encontrado")
	}
	return u, nil
}

// FindUserByID implementa Repository.
func (r *fakeRepo) FindUserByID(ctx context.Context, id string) (domainauth.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[id]
	if !ok {
		return domainauth.User{}, contract.NotFound("usuario no encontrado")
	}
	return u, nil
}

// CreateRefreshToken implementa Repository.
func (r *fakeRepo) CreateRefreshToken(ctx context.Context, token domainauth.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.createErr != nil {
		return r.createErr
	}
	token.ID = "rt-" + token.TokenHash[:8]
	r.tokensByHash[token.TokenHash] = token
	return nil
}

// FindRefreshTokenByHash implementa Repository.
func (r *fakeRepo) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (domainauth.RefreshToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.findErr != nil {
		return domainauth.RefreshToken{}, r.findErr
	}
	t, ok := r.tokensByHash[tokenHash]
	if !ok {
		return domainauth.RefreshToken{}, contract.NotFound("refresh token no encontrado")
	}
	return t, nil
}

// RevokeRefreshToken implementa Repository.
func (r *fakeRepo) RevokeRefreshToken(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tokensByHash[tokenHash]
	if !ok {
		return contract.NotFound("refresh token no encontrado")
	}
	if t.RevokedAt == nil {
		at := revokedAt
		t.RevokedAt = &at
		r.tokensByHash[tokenHash] = t
	}
	return nil
}

// FindTeamByAccessCode implementa Repository.
func (r *fakeRepo) FindTeamByAccessCode(ctx context.Context, accessCode string) (domainauth.CaptainCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.teamsByCode[accessCode]
	if !ok {
		return domainauth.CaptainCredential{}, contract.NotFound("equipo no encontrado")
	}
	return c, nil
}

// FindTeamByInvitationToken implementa Repository.
func (r *fakeRepo) FindTeamByInvitationToken(ctx context.Context, token string) (domainauth.CaptainCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.teamsByToken[token]
	if !ok {
		return domainauth.CaptainCredential{}, contract.NotFound("equipo no encontrado")
	}
	return c, nil
}

// revokedHashes devuelve los hashes de los tokens revocados.
func (r *fakeRepo) revokedHashes() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for hash, t := range r.tokensByHash {
		if t.RevokedAt != nil {
			out = append(out, hash)
		}
	}
	return out
}

// tokenCount devuelve cuantos refresh tokens hay persistidos.
func (r *fakeRepo) tokenCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tokensByHash)
}

package auth

import (
	"context"
	"time"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
)

// CreateRefreshToken persiste un refresh token.
//
// En la base de datos solo queda el hash SHA-256 del token: el valor en
// claro nunca se almacena.
func (r *Repository) CreateRefreshToken(ctx context.Context, token domainauth.RefreshToken) error {
	q := r.txm.Resolve(ctx)

	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at_utc)
		VALUES ($1, $2, $3)
		RETURNING id`

	var id string
	if err := q.QueryRow(ctx, query, token.UserID, token.TokenHash, token.ExpiresAt).Scan(&id); err != nil {
		return translateError(err, "no se pudo persistir el refresh token")
	}
	token.ID = id
	return nil
}

// FindRefreshTokenByHash busca un refresh token por su hash SHA-256.
func (r *Repository) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (domainauth.RefreshToken, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, user_id, token_hash, expires_at_utc, revoked_at_utc, created_at_utc
		FROM refresh_tokens
		WHERE token_hash = $1`

	var t domainauth.RefreshToken
	err := q.QueryRow(ctx, query, tokenHash).Scan(&t.ID, &t.UserID, &t.TokenHash,
		&t.ExpiresAt, &t.RevokedAt, &t.CreatedAt)
	if err != nil {
		return domainauth.RefreshToken{}, translateError(err, "refresh token no encontrado")
	}
	return t, nil
}

// RevokeRefreshToken marca el refresh token como revocado.
//
// Si el token ya estaba revocado, la operacion es idempotente: no se
// cambia la fecha original de revocacion.
func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	q := r.txm.Resolve(ctx)

	const query = `
		UPDATE refresh_tokens
		SET revoked_at_utc = COALESCE(revoked_at_utc, $2)
		WHERE token_hash = $1`

	if _, err := q.Exec(ctx, query, tokenHash, revokedAt); err != nil {
		return translateError(err, "no se pudo revocar el refresh token")
	}
	return nil
}

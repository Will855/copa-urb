package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// ensureAdmin crea el usuario Admin si no existe y deja su contrasena
// sincronizada con ADMIN_PASSWORD (la del entorno manda): si el admin ya
// existe con otro hash, se rota. Asi una rotacion de secretos se aplica de
// verdad y el seed sigue siendo idempotente.
func ensureAdmin(ctx context.Context, pool *postgres.Pool, hasher ports.PasswordHasher, creds seedCredentials) (string, error) {
	q := pool.Pool

	var existing, existingHash string
	err := q.QueryRow(ctx, `SELECT id, password_hash FROM users WHERE email = $1`, creds.AdminEmail).Scan(&existing, &existingHash)
	switch {
	case err == nil:
		if hasher.Verify(existingHash, creds.AdminPassword) {
			return existing, nil
		}
		hash, herr := hasher.Hash(creds.AdminPassword)
		if herr != nil {
			return "", fmt.Errorf("no se pudo hashear la password: %w", herr)
		}
		if _, uerr := q.Exec(ctx,
			`UPDATE users SET password_hash = $1, updated_at_utc = now() WHERE id = $2`, hash, existing); uerr != nil {
			return "", fmt.Errorf("no se pudo actualizar la password del admin: %w", uerr)
		}
		return existing, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return "", fmt.Errorf("no se pudo consultar el admin: %w", err)
	}

	hash, err := hasher.Hash(creds.AdminPassword)
	if err != nil {
		return "", fmt.Errorf("no se pudo hashear la password: %w", err)
	}

	fullName := "Administrador"
	if creds.Development {
		fullName = "Admin Desarrollo"
	}

	var id string
	err = q.QueryRow(ctx, `
		INSERT INTO users (email, full_name, password_hash, role)
		VALUES ($1, $2, $3, 'ADMIN')
		RETURNING id
	`, creds.AdminEmail, fullName, hash).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el admin: %w", err)
	}
	return id, nil
}

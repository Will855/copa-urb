package main

import (
	"context"
	"fmt"

	"github.com/copaurb/futsalpro/backend/internal/adapters/postgres"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// ensureAdmin crea el usuario Admin de desarrollo si no existe.
func ensureAdmin(ctx context.Context, pool *postgres.Pool, hasher ports.PasswordHasher) (string, error) {
	q := pool.Pool

	// Idempotencia: si el email ya existe, se reutiliza.
	var existing string
	err := q.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, devAdminEmail).Scan(&existing)
	if err == nil {
		return existing, nil
	}

	hash, err := hasher.Hash(devAdminPassword)
	if err != nil {
		return "", fmt.Errorf("no se pudo hashear la password: %w", err)
	}

	var id string
	err = q.QueryRow(ctx, `
		INSERT INTO users (email, full_name, password_hash, role)
		VALUES ($1, $2, $3, 'ADMIN')
		RETURNING id
	`, devAdminEmail, "Admin Desarrollo", hash).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el admin: %w", err)
	}
	return id, nil
}

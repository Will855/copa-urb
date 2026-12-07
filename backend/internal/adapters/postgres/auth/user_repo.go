package auth

import (
	"context"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// FindUserByEmail busca un usuario de staff por su correo.
//
// La comparacion se hace con lower() en ambos lados: la columna es CITEXT
// (case-insensitive) y asi la consulta es determinista tambien cuando el
// indice no es el de la expresion.
func (r *Repository) FindUserByEmail(ctx context.Context, email string) (domainauth.User, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, email::text, full_name, password_hash, role, is_active,
		       created_at_utc, updated_at_utc
		FROM users
		WHERE lower(email::text) = lower($1)`

	return scanUser(q.QueryRow(ctx, query, email))
}

// FindUserByID busca un usuario de staff por su identificador.
func (r *Repository) FindUserByID(ctx context.Context, id string) (domainauth.User, error) {
	q := r.txm.Resolve(ctx)

	const query = `
		SELECT id, email::text, full_name, password_hash, role, is_active,
		       created_at_utc, updated_at_utc
		FROM users
		WHERE id = $1`

	return scanUser(q.QueryRow(ctx, query, id))
}

// userSelect es la proyeccion comun de la tabla users.
const userSelect = `
	SELECT id, email::text, full_name, password_hash, role, is_active,
	       created_at_utc, updated_at_utc
	FROM users`

// scanUser mapea una fila de users al dominio.
func scanUser(row interface{ Scan(dest ...any) error }) (domainauth.User, error) {
	var u domainauth.User
	var role string
	err := row.Scan(&u.ID, &u.Email, &u.FullName, &u.PasswordHash, &role,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return domainauth.User{}, translateError(err, "usuario no encontrado")
	}
	u.Role = contract.Role(role)
	return u, nil
}

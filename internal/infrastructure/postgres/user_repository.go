package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// UserRepository implementa domain.UserRepository sobre PostgreSQL.
type UserRepository struct {
	db *DB
}

// NewUserRepository construye el repositorio de usuarios.
func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

const userColumns = `id, company_id, email, password_hash, full_name, role, is_active, last_login_at, created_at, updated_at`

// Create inserta un usuario.
func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO users (` + userColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err = q.Exec(ctx, query,
		u.ID, u.CompanyID, u.Email, u.PasswordHash, u.FullName,
		string(u.Role), u.IsActive, u.LastLoginAt, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insertando usuario: %w", translateError(err))
	}
	return nil
}

// GetByID recupera un usuario por identificador.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + userColumns + ` FROM users WHERE id = $1`

	u, err := scanUser(q.QueryRow(ctx, query, id))
	if err != nil {
		return nil, fmt.Errorf("consultando usuario: %w", translateError(err))
	}
	return u, nil
}

// GetByEmail recupera un usuario por correo. El correo se normaliza a minusculas.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + userColumns + ` FROM users WHERE email = $1`

	u, err := scanUser(q.QueryRow(ctx, query, strings.ToLower(strings.TrimSpace(email))))
	if err != nil {
		return nil, fmt.Errorf("consultando usuario por email: %w", translateError(err))
	}
	return u, nil
}

// TouchLastLogin registra la fecha del ultimo inicio de sesion.
func (r *UserRepository) TouchLastLogin(ctx context.Context, id uuid.UUID) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `UPDATE users SET last_login_at = $2, updated_at = $2 WHERE id = $1`

	tag, err := q.Exec(ctx, query, id, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("actualizando last_login_at: %w", translateError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanUser(row rowScanner) (*domain.User, error) {
	var (
		u    domain.User
		role string
	)
	err := row.Scan(&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FullName,
		&role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = domain.Role(role)
	return &u, nil
}

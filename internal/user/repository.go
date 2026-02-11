package user

import (
    "context"
    "database/sql"
)

type PostgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
    return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (*User, error) {
    query := `SELECT id, username, password_hash, email, full_name, created_at, updated_at FROM users WHERE id = $1`
    return r.scanUser(r.db.QueryRowContext(ctx, query, id))
}

func (r *PostgresRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
    query := `SELECT id, username, password_hash, email, full_name, created_at, updated_at FROM users WHERE username = $1`
    return r.scanUser(r.db.QueryRowContext(ctx, query, username))
}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    query := `SELECT id, username, password_hash, email, full_name, created_at, updated_at FROM users WHERE email = $1`
    return r.scanUser(r.db.QueryRowContext(ctx, query, email))
}

func (r *PostgresRepository) scanUser(row *sql.Row) (*User, error) {
    var u User
    if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Email, &u.FullName, &u.CreatedAt, &u.UpdatedAt); err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrUserNotFound
        }
        return nil, err
    }
    return &u, nil
}

func (r *PostgresRepository) Save(ctx context.Context, user *User) error {
    query := `
        INSERT INTO users (id, username, password_hash, email, full_name, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        ON CONFLICT (id) DO UPDATE
        SET email = $4, full_name = $5, password_hash = $3, updated_at = $7
    `
    // Note: On conflict is for updates. We should strictly handle ID conflict vs Username/Email conflict.
    // Username/Email uniqueness should be enforced by DB constraints.
    
    _, err := r.db.ExecContext(ctx, query, user.ID, user.Username, user.PasswordHash, user.Email, user.FullName, user.CreatedAt, user.UpdatedAt)
    return err
}

func (r *PostgresRepository) InitSchema(ctx context.Context) error {
    query := `
        CREATE TABLE IF NOT EXISTS users (
            id TEXT PRIMARY KEY,
            username TEXT NOT NULL UNIQUE,
            password_hash TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            full_name TEXT,
            created_at TIMESTAMP WITH TIME ZONE,
            updated_at TIMESTAMP WITH TIME ZONE
        );
    `
    _, err := r.db.ExecContext(ctx, query)
    return err
}

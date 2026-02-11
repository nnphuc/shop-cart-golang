package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"shop-cart-golang/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type postgresCartRepository struct {
	db *sql.DB
}

func NewPostgresCartRepository(db *sql.DB) domain.CartRepository {
	return &postgresCartRepository{
		db: db,
	}
}

func (r *postgresCartRepository) Get(ctx context.Context, id string) (*domain.Cart, error) {
	query := `SELECT id, items, created_at, updated_at FROM carts WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var cart domain.Cart
	var itemsJSON []byte

	err := row.Scan(&cart.ID, &itemsJSON, &cart.CreatedAt, &cart.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrCartNotFound
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	if err := json.Unmarshal(itemsJSON, &cart.Items); err != nil {
		return nil, fmt.Errorf("failed to unmarshal items: %w", err)
	}

	return &cart, nil
}

func (r *postgresCartRepository) Save(ctx context.Context, cart *domain.Cart) error {
	itemsJSON, err := json.Marshal(cart.Items)
	if err != nil {
		return fmt.Errorf("failed to marshal items: %w", err)
	}

	query := `
		INSERT INTO carts (id, items, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET items = $2, updated_at = $4
	`

	_, err = r.db.ExecContext(ctx, query, cart.ID, itemsJSON, cart.CreatedAt, cart.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to save cart: %w", err)
	}

	return nil
}

// InitSchema creates the necessary tables. 
// In a real app, use migrations (golang-migrate).
func (r *postgresCartRepository) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS carts (
			id TEXT PRIMARY KEY,
			items JSONB NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE,
			updated_at TIMESTAMP WITH TIME ZONE
		);
	`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

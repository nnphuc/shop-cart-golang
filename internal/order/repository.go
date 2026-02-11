package order

import (
    "context"
    "database/sql"
    "encoding/json"
)

type PostgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
    return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Order, error) {
    // Implementation needed if we want GET /orders/{id}
    return nil, nil // TODO
}

func (r *PostgresRepository) Save(ctx context.Context, order *Order) error {
    itemsJSON, err := json.Marshal(order.Items)
    if err != nil {
        return err
    }

    query := `
        INSERT INTO orders (id, cart_id, user_id, items, total_amount, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `
    // Missing ON CONFLICT for updates. For simplistic "create order", insert is enough.
    
    _, err = r.db.ExecContext(ctx, query, order.ID, order.CartID, order.UserID, itemsJSON, order.TotalAmount, order.Status, order.CreatedAt, order.UpdatedAt)
    return err
}

func (r *PostgresRepository) InitSchema(ctx context.Context) error {
    query := `
        CREATE TABLE IF NOT EXISTS orders (
            id TEXT PRIMARY KEY,
            cart_id TEXT NOT NULL,
            user_id TEXT NOT NULL,
            items JSONB NOT NULL,
            total_amount DECIMAL(10, 2) NOT NULL,
            status TEXT NOT NULL,
            created_at TIMESTAMP WITH TIME ZONE,
            updated_at TIMESTAMP WITH TIME ZONE
        );
    `
    _, err := r.db.ExecContext(ctx, query)
    return err
}

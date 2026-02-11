package item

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

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Item, error) {
    query := `SELECT id, name, description, price, shop_id, stock, created_at, updated_at FROM items WHERE id = $1`
    row := r.db.QueryRowContext(ctx, query, id)
    
    var i Item
    if err := row.Scan(&i.ID, &i.Name, &i.Description, &i.Price, &i.ShopID, &i.Stock, &i.CreatedAt, &i.UpdatedAt); err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrItemNotFound
        }
        return nil, err
    }
    return &i, nil
}

func (r *PostgresRepository) ListByShop(ctx context.Context, shopID string) ([]*Item, error) {
    query := `SELECT id, name, description, price, shop_id, stock, created_at, updated_at FROM items WHERE shop_id = $1`
    rows, err := r.db.QueryContext(ctx, query, shopID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var items []*Item
    for rows.Next() {
        var i Item
        if err := rows.Scan(&i.ID, &i.Name, &i.Description, &i.Price, &i.ShopID, &i.Stock, &i.CreatedAt, &i.UpdatedAt); err != nil {
            return nil, err
        }
        items = append(items, &i)
    }
    return items, nil
}

func (r *PostgresRepository) Save(ctx context.Context, item *Item) error {
    query := `
        INSERT INTO items (id, name, description, price, shop_id, stock, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        ON CONFLICT (id) DO UPDATE
        SET name = $2, description = $3, price = $4, shop_id = $5, stock = $6, updated_at = $8
    `
    _, err := r.db.ExecContext(ctx, query, item.ID, item.Name, item.Description, item.Price, item.ShopID, item.Stock, item.CreatedAt, item.UpdatedAt)
    return err
}

func (r *PostgresRepository) InitSchema(ctx context.Context) error {
    query := `
        CREATE TABLE IF NOT EXISTS items (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            description TEXT,
            price DECIMAL(10, 2) NOT NULL,
            shop_id TEXT NOT NULL,
            stock INT NOT NULL,
            created_at TIMESTAMP WITH TIME ZONE,
            updated_at TIMESTAMP WITH TIME ZONE
        );
    `
    _, err := r.db.ExecContext(ctx, query)
    return err
}

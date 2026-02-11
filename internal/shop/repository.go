package shop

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

func (r *PostgresRepository) Get(ctx context.Context, id string) (*Shop, error) {
    query := `SELECT id, name, owner_id, created_at, updated_at FROM shops WHERE id = $1`
    row := r.db.QueryRowContext(ctx, query, id)
    
    var s Shop
    if err := row.Scan(&s.ID, &s.Name, &s.OwnerID, &s.CreatedAt, &s.UpdatedAt); err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrShopNotFound
        }
        return nil, err
    }
    return &s, nil
}

func (r *PostgresRepository) Save(ctx context.Context, shop *Shop) error {
    query := `
        INSERT INTO shops (id, name, owner_id, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (id) DO UPDATE
        SET name = $2, owner_id = $3, updated_at = $5
    `
    _, err := r.db.ExecContext(ctx, query, shop.ID, shop.Name, shop.OwnerID, shop.CreatedAt, shop.UpdatedAt)
    return err
}

func (r *PostgresRepository) List(ctx context.Context) ([]*Shop, error) {
    query := `SELECT id, name, owner_id, created_at, updated_at FROM shops`
    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var shops []*Shop
    for rows.Next() {
        var s Shop
        if err := rows.Scan(&s.ID, &s.Name, &s.OwnerID, &s.CreatedAt, &s.UpdatedAt); err != nil {
            return nil, err
        }
        shops = append(shops, &s)
    }
    return shops, nil
}

func (r *PostgresRepository) InitSchema(ctx context.Context) error {
    query := `
        CREATE TABLE IF NOT EXISTS shops (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            owner_id TEXT NOT NULL,
            created_at TIMESTAMP WITH TIME ZONE,
            updated_at TIMESTAMP WITH TIME ZONE
        );
    `
    _, err := r.db.ExecContext(ctx, query)
    return err
}

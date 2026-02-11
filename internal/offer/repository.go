package offer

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

func (r *PostgresRepository) GetByCode(ctx context.Context, code string) (*Offer, error) {
    query := `SELECT id, code, discount_amount, is_percentage, valid_from, valid_to FROM offers WHERE code = $1`
    row := r.db.QueryRowContext(ctx, query, code)
    
    var o Offer
    if err := row.Scan(&o.ID, &o.Code, &o.DiscountAmount, &o.IsPercentage, &o.ValidFrom, &o.ValidTo); err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrOfferNotFound
        }
        return nil, err
    }
    return &o, nil
}

func (r *PostgresRepository) Save(ctx context.Context, offer *Offer) error {
    query := `
        INSERT INTO offers (id, code, discount_amount, is_percentage, valid_from, valid_to)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (id) DO UPDATE
        SET code = $2, discount_amount = $3, is_percentage = $4, valid_from = $5, valid_to = $6
    `
    _, err := r.db.ExecContext(ctx, query, offer.ID, offer.Code, offer.DiscountAmount, offer.IsPercentage, offer.ValidFrom, offer.ValidTo)
    return err
}

func (r *PostgresRepository) InitSchema(ctx context.Context) error {
    query := `
        CREATE TABLE IF NOT EXISTS offers (
            id TEXT PRIMARY KEY,
            code TEXT NOT NULL UNIQUE,
            discount_amount DECIMAL(10, 2) NOT NULL,
            is_percentage BOOLEAN DEFAULT FALSE,
            valid_from TIMESTAMP WITH TIME ZONE,
            valid_to TIMESTAMP WITH TIME ZONE
        );
    `
    _, err := r.db.ExecContext(ctx, query)
    return err
}

package item

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	ShopID      string    `json:"shop_id"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var (
	ErrItemNotFound = errors.New("item not found")
)

type Repository interface {
	Get(ctx context.Context, id string) (*Item, error)
	ListByShop(ctx context.Context, shopID string) ([]*Item, error)
	Save(ctx context.Context, item *Item) error
}

type Service interface {
	GetItem(ctx context.Context, id string) (*Item, error)
	CreateItem(ctx context.Context, name, desc, shopID string, price float64, stock int) (*Item, error)
	ListItemsByShop(ctx context.Context, shopID string) ([]*Item, error)
}

// Implementation

type itemService struct {
    repo Repository
}

func NewService(repo Repository) Service {
    return &itemService{repo: repo}
}

func (s *itemService) GetItem(ctx context.Context, id string) (*Item, error) {
    return s.repo.Get(ctx, id)
}

func (s *itemService) ListItemsByShop(ctx context.Context, shopID string) ([]*Item, error) {
    return s.repo.ListByShop(ctx, shopID)
}

func (s *itemService) CreateItem(ctx context.Context, name, desc, shopID string, price float64, stock int) (*Item, error) {
    item := &Item{
        ID:          uuid.New().String(),
        Name:        name,
        Description: desc,
        ShopID:      shopID,
        Price:       price,
        Stock:       stock,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }
    if err := s.repo.Save(ctx, item); err != nil {
        return nil, err
    }
    return item, nil
}

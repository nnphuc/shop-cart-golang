package shop

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Shop struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrShopNotFound = errors.New("shop not found")
)

type Repository interface {
	Get(ctx context.Context, id string) (*Shop, error)
	Save(ctx context.Context, shop *Shop) error
    List(ctx context.Context) ([]*Shop, error)
}

type Service interface {
	GetShop(ctx context.Context, id string) (*Shop, error)
	CreateShop(ctx context.Context, name, ownerID string) (*Shop, error)
    ListShops(ctx context.Context) ([]*Shop, error)
}

// Implementation

type shopService struct {
    repo Repository
}

func NewService(repo Repository) Service {
    return &shopService{repo: repo}
}

func (s *shopService) GetShop(ctx context.Context, id string) (*Shop, error) {
    return s.repo.Get(ctx, id)
}

func (s *shopService) ListShops(ctx context.Context) ([]*Shop, error) {
    return s.repo.List(ctx)
}

func (s *shopService) CreateShop(ctx context.Context, name, ownerID string) (*Shop, error) {
    shop := &Shop{
        ID:        uuid.New().String(),
        Name:      name,
        OwnerID:   ownerID,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    if err := s.repo.Save(ctx, shop); err != nil {
        return nil, err
    }
    return shop, nil
}

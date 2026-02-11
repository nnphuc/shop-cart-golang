package repository

import (
	"context"
	"sync"

	"shop-cart-golang/internal/domain"
)

type memoryCartRepository struct {
	mu    sync.RWMutex
	carts map[string]*domain.Cart
}

func NewMemoryCartRepository() domain.CartRepository {
	return &memoryCartRepository{
		carts: make(map[string]*domain.Cart),
	}
}

func (r *memoryCartRepository) Get(ctx context.Context, id string) (*domain.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cart, ok := r.carts[id]
	if !ok {
		return nil, domain.ErrCartNotFound
	}
	return cart, nil
}

func (r *memoryCartRepository) Save(ctx context.Context, cart *domain.Cart) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.carts[cart.ID] = cart
	return nil
}

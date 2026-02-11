package service

import (
	"context"

	"shop-cart-golang/internal/domain"
)

type cartService struct {
	repo domain.CartRepository
}

func NewCartService(repo domain.CartRepository) domain.CartService {
	return &cartService{
		repo: repo,
	}
}

func (s *cartService) GetCart(ctx context.Context, cartID string) (*domain.Cart, error) {
	return s.repo.Get(ctx, cartID)
}

func (s *cartService) Create(ctx context.Context) (*domain.Cart, error) {
	cart := domain.NewCart()
	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}
	return cart, nil
}

func (s *cartService) AddItem(ctx context.Context, cartID string, item domain.Item) (*domain.Cart, error) {
	// If no cartID is provided, create a new cart
	if cartID == "" {
		cart := domain.NewCart()
		if err := s.repo.Save(ctx, cart); err != nil {
			return nil, err
		}
		// Update cartID to the new cart's ID so we can proceed to add item
		cartID = cart.ID
	}

	// Retrieve the cart
	cart, err := s.repo.Get(ctx, cartID)
	if err != nil {
		if err == domain.ErrCartNotFound {
			return nil, err
		}
		return nil, err
	}

	if err := cart.AddItem(item); err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

func (s *cartService) RemoveItem(ctx context.Context, cartID string, itemID string) (*domain.Cart, error) {
	cart, err := s.repo.Get(ctx, cartID)
	if err != nil {
		return nil, err
	}

	if err := cart.RemoveItem(itemID); err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

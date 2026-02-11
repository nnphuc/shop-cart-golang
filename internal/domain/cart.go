package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Item represents an item in the shopping cart.
type Item struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

// Cart represents a user's shopping cart.
type Cart struct {
	ID        string    `json:"id"`
	Items     []Item    `json:"items"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AddItem adds an item to the cart. If the item already exists, updates the quantity.
func (c *Cart) AddItem(item Item) error {
	if item.Quantity <= 0 {
		return errors.New("item quantity must be greater than 0")
	}

	for i, existingItem := range c.Items {
		if existingItem.ID == item.ID {
			c.Items[i].Quantity += item.Quantity
			c.UpdatedAt = time.Now()
			return nil
		}
	}

	c.Items = append(c.Items, item)
	c.UpdatedAt = time.Now()
	return nil
}

// RemoveItem removes an item from the cart by ID.
func (c *Cart) RemoveItem(itemID string) error {
	for i, item := range c.Items {
		if item.ID == itemID {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			c.UpdatedAt = time.Now()
			return nil
		}
	}
	return errors.New("item not found in cart")
}

// NewCart creates a new empty cart with a unique ID.
func NewCart() *Cart {
	return &Cart{
		ID:        uuid.New().String(),
		Items:     []Item{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Repository Interface
type CartRepository interface {
	Get(ctx context.Context, id string) (*Cart, error)
	Save(ctx context.Context, cart *Cart) error
}

// Service Interface
type CartService interface {
	GetCart(ctx context.Context, cartID string) (*Cart, error)
	Create(ctx context.Context) (*Cart, error)
	AddItem(ctx context.Context, cartID string, item Item) (*Cart, error)
	RemoveItem(ctx context.Context, cartID string, itemID string) (*Cart, error)
}

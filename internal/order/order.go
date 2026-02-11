package order

import (
    "context"
    "errors"
    "time"
    
    "shop-cart-golang/internal/domain"
)

type Order struct {
    ID          string        `json:"id"`
    CartID      string        `json:"cart_id"`
    UserID      string        `json:"user_id"` // Simplified
    Items       []domain.Item `json:"items"`
    TotalAmount float64       `json:"total_amount"`
    Status      string        `json:"status"` // PENDING, PAID, CANCELLED
    CreatedAt   time.Time     `json:"created_at"`
    UpdatedAt   time.Time     `json:"updated_at"`
}

type Repository interface {
    Save(ctx context.Context, order *Order) error
    Get(ctx context.Context, id string) (*Order, error)
}

type Service interface {
    CreateOrder(ctx context.Context, cartID, userID, offerCode, paymentMethod string) (*Order, error)
}

// Dependencies
type CartService interface {
    GetCart(ctx context.Context, id string) (*domain.Cart, error)
    // ClearCart? 
}

type PaymentService interface {
    ProcessPayment(ctx context.Context, orderID string, amount float64, method string) error
}

type OfferService interface {
    ValidateOffer(ctx context.Context, code string) (float64, bool, error) // Returns amount, isPercentage, error
}

type ItemService interface {
    // CheckStock?
}

// For simplicity, I will inject specific services interfaces defined here or reuse implementation types if cyclic deps not an issue. 
// Go cyclic deps are strict. So I should define interfaces here.

// I need to implement Service that uses these.

var (
    ErrEmptyCart = errors.New("cart is empty")
)

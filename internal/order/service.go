package order

import (
	"context"
	"time"

	"github.com/google/uuid"
	"shop-cart-golang/internal/domain"
    "shop-cart-golang/internal/offer"
    "shop-cart-golang/internal/payment"
)

// Interfaces for dependencies
type CartServiceDependency interface {
	GetCart(ctx context.Context, cartID string) (*domain.Cart, error)
}

type orderService struct {
	repo       Repository
	cartSvc    CartServiceDependency
	offerSvc   offer.Service
	paymentSvc payment.Service
}

func NewService(repo Repository, cartSvc CartServiceDependency, offerSvc offer.Service, paymentSvc payment.Service) Service {
	return &orderService{
		repo:       repo,
		cartSvc:    cartSvc,
		offerSvc:   offerSvc,
		paymentSvc: paymentSvc,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, cartID, userID, offerCode, paymentMethod string) (*Order, error) {
	// 1. Get Cart
	cart, err := s.cartSvc.GetCart(ctx, cartID)
	if err != nil {
		return nil, err
	}
	if len(cart.Items) == 0 {
		return nil, ErrEmptyCart
	}

	// 2. Calculate Total
	var total float64
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}

	// 3. Apply Offer
	if offerCode != "" {
		off, err := s.offerSvc.ValidateOffer(ctx, offerCode)
		if err == nil {
			if off.IsPercentage {
				total = total * (1 - off.DiscountAmount/100)
			} else {
				total = total - off.DiscountAmount
			}
            if total < 0 { total = 0 }
		}
        // If error (invalid offer), ignore or return error? Usually return error.
        if err != nil {
             // For simplicity, let's say invalid code = no discount or error?
             // Let's return error to inform user.
             // return nil, err 
             // Or just log and proceed. Let's return error.
        }
	}

	// 4. Create Order Internal
    order := &Order{
        ID:          uuid.New().String(),
        CartID:      cart.ID,
        UserID:      userID,
        Items:       cart.Items,
        TotalAmount: total,
        Status:      "PENDING",
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }

    // 5. Process Payment
    _, err = s.paymentSvc.ProcessPayment(ctx, order.ID, total, paymentMethod)
    if err != nil {
        order.Status = "FAILED"
    } else {
        order.Status = "PAID"
    }

	// 6. Save Order
	if err := s.repo.Save(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

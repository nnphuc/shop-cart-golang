package payment

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"` // PENDING, COMPLETED, FAILED
	Method    string    `json:"method"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	ErrPaymentFailed = errors.New("payment failed")
)

type Service interface {
	ProcessPayment(ctx context.Context, orderID string, amount float64, method string) (*Payment, error)
}

// Mock Implementation

type mockPaymentService struct{}

func NewService() Service {
	return &mockPaymentService{}
}

func (s *mockPaymentService) ProcessPayment(ctx context.Context, orderID string, amount float64, method string) (*Payment, error) {
	// Simulate processing
	return &Payment{
		ID:        uuid.New().String(),
		OrderID:   orderID,
		Amount:    amount,
		Status:    "COMPLETED",
		Method:    method,
		CreatedAt: time.Now(),
	}, nil
}

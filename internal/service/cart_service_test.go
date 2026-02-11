package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"shop-cart-golang/internal/domain"
	"shop-cart-golang/internal/service"
)

// MockRepository is a mock implementation of domain.CartRepository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Get(ctx context.Context, id string) (*domain.Cart, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Cart), args.Error(1)
}

func (m *MockRepository) Save(ctx context.Context, cart *domain.Cart) error {
	args := m.Called(ctx, cart)
	return args.Error(0)
}

func TestCartService_Create(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := service.NewCartService(mockRepo)
	ctx := context.Background()

	mockRepo.On("Save", ctx, mock.AnythingOfType("*domain.Cart")).Return(nil)

	cart, err := svc.Create(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, cart)
	assert.NotEmpty(t, cart.ID)
	mockRepo.AssertExpectations(t)
}

func TestCartService_GetCart(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := service.NewCartService(mockRepo)
	ctx := context.Background()
	cartID := "test-cart-id"
	expectedCart := &domain.Cart{ID: cartID}

	mockRepo.On("Get", ctx, cartID).Return(expectedCart, nil)

	cart, err := svc.GetCart(ctx, cartID)

	assert.NoError(t, err)
	assert.Equal(t, expectedCart, cart)
	mockRepo.AssertExpectations(t)
}

func TestCartService_AddItem_NewCart(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := service.NewCartService(mockRepo)
	ctx := context.Background()
	item := domain.Item{ID: "item1", Quantity: 1, Price: 10.0}

	// Expect Save to be called for new cart creation
	mockRepo.On("Save", ctx, mock.AnythingOfType("*domain.Cart")).Return(nil).Once()
	
    // Expect Get to be called after creation logic (implementation detail: AddItem refetching? No, let's check implementation)
    // Implementation:
    // 1. if cartID == "", Create new cart -> Save. cartID = newID.
    // 2. Get(cartID) -> returns cart.
    // 3. cart.AddItem -> modified.
    // 4. Save(cart) -> saved.

    // So we need:
    // 1. Save (create)
    // 2. Get (retrieve created)
    // 3. Save (update with item)
    
    // Actually, checking implementation of AddItem again:
    /*
	if cartID == "" {
		cart := domain.NewCart()
		if err := s.repo.Save(ctx, cart); err != nil { ... }
		cartID = cart.ID
	}
	cart, err := s.repo.Get(ctx, cartID)
    ...
    if err := s.repo.Save(ctx, cart); err != nil { ... }
    */

    mockRepo.On("Get", ctx, mock.AnythingOfType("string")).Return(&domain.Cart{ID: "new-id", Items: []domain.Item{}}, nil)
    mockRepo.On("Save", ctx, mock.MatchedBy(func(c *domain.Cart) bool {
        return len(c.Items) == 1 && c.Items[0].ID == "item1"
    })).Return(nil).Once()

	cart, err := svc.AddItem(ctx, "", item)

	assert.NoError(t, err)
	assert.NotNil(t, cart)
	assert.Equal(t, 1, len(cart.Items))
	mockRepo.AssertExpectations(t)
}

func TestCartService_AddItem_ExistingCart(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := service.NewCartService(mockRepo)
	ctx := context.Background()
	cartID := "existing-cart"
	item := domain.Item{ID: "item1", Quantity: 1, Price: 10.0}
    existingCart := &domain.Cart{ID: cartID, Items: []domain.Item{}}

	mockRepo.On("Get", ctx, cartID).Return(existingCart, nil)
	mockRepo.On("Save", ctx, existingCart).Return(nil)

	cart, err := svc.AddItem(ctx, cartID, item)

	assert.NoError(t, err)
	assert.Equal(t, 1, len(cart.Items))
	mockRepo.AssertExpectations(t)
}

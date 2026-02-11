package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"shop-cart-golang/internal/domain"
	"shop-cart-golang/internal/handler"
)

// MockService is a mock implementation of domain.CartService
type MockService struct {
	mock.Mock
}

func (m *MockService) GetCart(ctx context.Context, cartID string) (*domain.Cart, error) {
	args := m.Called(ctx, cartID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Cart), args.Error(1)
}

func (m *MockService) Create(ctx context.Context) (*domain.Cart, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Cart), args.Error(1)
}

func (m *MockService) AddItem(ctx context.Context, cartID string, item domain.Item) (*domain.Cart, error) {
	args := m.Called(ctx, cartID, item)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Cart), args.Error(1)
}

func (m *MockService) RemoveItem(ctx context.Context, cartID string, itemID string) (*domain.Cart, error) {
	args := m.Called(ctx, cartID, itemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Cart), args.Error(1)
}

func TestCartHandler_CreateCart(t *testing.T) {
	mockSvc := new(MockService)
	h := handler.NewCartHandler(mockSvc)
	
    // Expectation
    expectedCart := &domain.Cart{ID: "new-cart"}
    mockSvc.On("Create", mock.Anything).Return(expectedCart, nil)

	req, _ := http.NewRequest("POST", "/carts", nil)
	rr := httptest.NewRecorder()

    // We need to setup router to test middleware/params if any, but CreateCart has none.
    // However, handler function signature matches, so we can call directly.
	http.HandlerFunc(h.CreateCart).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
    assert.Contains(t, rr.Body.String(), "new-cart")
	mockSvc.AssertExpectations(t)
}

func TestCartHandler_GetCart(t *testing.T) {
	mockSvc := new(MockService)
	h := handler.NewCartHandler(mockSvc)
	
    cartID := "test-id"
    expectedCart := &domain.Cart{ID: cartID}
    mockSvc.On("GetCart", mock.Anything, cartID).Return(expectedCart, nil)

	req, _ := http.NewRequest("GET", "/carts/"+cartID, nil)
    
    // We need to inject chi context for URLParam to work
    rctx := chi.NewRouteContext()
	rctx.URLParams.Add("cart_id", cartID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
    
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.GetCart).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
    assert.Contains(t, rr.Body.String(), cartID)
	mockSvc.AssertExpectations(t)
}

func TestCartHandler_AddItem(t *testing.T) {
	mockSvc := new(MockService)
	h := handler.NewCartHandler(mockSvc)
	
    cartID := "test-id"
    item := domain.Item{ID: "item1", Quantity: 1, Price: 10}
    expectedCart := &domain.Cart{ID: cartID, Items: []domain.Item{item}}
    
    mockSvc.On("AddItem", mock.Anything, cartID, item).Return(expectedCart, nil)

    body, _ := json.Marshal(item)
	req, _ := http.NewRequest("POST", "/carts/"+cartID+"/items", bytes.NewBuffer(body))
    
    rctx := chi.NewRouteContext()
	rctx.URLParams.Add("cart_id", cartID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
    
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.AddItem).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
    assert.Contains(t, rr.Body.String(), "item1")
	mockSvc.AssertExpectations(t)
}

func TestCartHandler_GetCart_NotFound(t *testing.T) {
    mockSvc := new(MockService)
	h := handler.NewCartHandler(mockSvc)
	
    cartID := "missing-id"
    mockSvc.On("GetCart", mock.Anything, cartID).Return(nil, domain.ErrCartNotFound)

	req, _ := http.NewRequest("GET", "/carts/"+cartID, nil)
    rctx := chi.NewRouteContext()
	rctx.URLParams.Add("cart_id", cartID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
    
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.GetCart).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	mockSvc.AssertExpectations(t)
}

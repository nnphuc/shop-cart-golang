package user_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
    "strings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"shop-cart-golang/internal/user"
)

// MockService
type MockService struct {
	mock.Mock
}

func (m *MockService) Register(ctx context.Context, username, password, email, fullName string) (*user.User, error) {
	args := m.Called(ctx, username, password, email, fullName)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockService) Login(ctx context.Context, username, password string) (string, error) {
	args := m.Called(ctx, username, password)
	return args.String(0), args.Error(1)
}

func (m *MockService) GetProfile(ctx context.Context, id string) (*user.User, error) {
	args := m.Called(ctx, id)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockService) UpdateProfile(ctx context.Context, id, fullName, email string) (*user.User, error) {
    args := m.Called(ctx, id, fullName, email)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockService) ChangePassword(ctx context.Context, id, old, new string) error {
    args := m.Called(ctx, id, old, new)
    return args.Error(0)
}

func TestUserHandler_Register(t *testing.T) {
    mockSvc := new(MockService)
    h := user.NewHandler(mockSvc)
    
    newUser := &user.User{ID: "1", Username: "user", Email: "mail"}
    mockSvc.On("Register", mock.Anything, "user", "pass", "mail", "name").Return(newUser, nil)
    
    body := `{"username":"user","password":"pass","email":"mail","full_name":"name"}`
    req, _ := http.NewRequest("POST", "/register", strings.NewReader(body))
    rr := httptest.NewRecorder()
    
    http.HandlerFunc(h.Register).ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusCreated, rr.Code)
    assert.Contains(t, rr.Body.String(), "user")
}

func TestUserHandler_Login(t *testing.T) {
    mockSvc := new(MockService)
    h := user.NewHandler(mockSvc)
    
    mockSvc.On("Login", mock.Anything, "user", "pass").Return("token123", nil)
    
    body := `{"username":"user","password":"pass"}`
    req, _ := http.NewRequest("POST", "/login", strings.NewReader(body))
    rr := httptest.NewRecorder()
    
    http.HandlerFunc(h.Login).ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusOK, rr.Code)
    assert.Contains(t, rr.Body.String(), "token123")
}

func TestUserHandler_GetProfile_Unauthorized(t *testing.T) {
    mockSvc := new(MockService)
    h := user.NewHandler(mockSvc)
    
    // No context with userID
    req, _ := http.NewRequest("GET", "/profile", nil)
    rr := httptest.NewRecorder()
    
    http.HandlerFunc(h.GetProfile).ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestUserHandler_GetProfile_Success(t *testing.T) {
    mockSvc := new(MockService)
    h := user.NewHandler(mockSvc)
    
    u := &user.User{ID: "123", Username: "user"}
    mockSvc.On("GetProfile", mock.Anything, "123").Return(u, nil)
    
    req, _ := http.NewRequest("GET", "/profile", nil)
    // Inject user_id into context (simulating middleware)
    ctx := context.WithValue(req.Context(), "user_id", "123")
    req = req.WithContext(ctx)
    
    rr := httptest.NewRecorder()
    
    http.HandlerFunc(h.GetProfile).ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusOK, rr.Code)
    assert.Contains(t, rr.Body.String(), "123")
}

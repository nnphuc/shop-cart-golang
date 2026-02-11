package user_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
    "golang.org/x/crypto/bcrypt"
	"shop-cart-golang/internal/user"
)

// MockRepository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Get(ctx context.Context, id string) (*user.User, error) {
	args := m.Called(ctx, id)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockRepository) GetByUsername(ctx context.Context, username string) (*user.User, error) {
	args := m.Called(ctx, username)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	args := m.Called(ctx, email)
    if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockRepository) Save(ctx context.Context, u *user.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func TestUserService_Register(t *testing.T) {
    mockRepo := new(MockRepository)
    svc := user.NewService(mockRepo, "secret")
    ctx := context.Background()
    
    // Expect checks for existing user
    mockRepo.On("GetByUsername", ctx, "newuser").Return(nil, user.ErrUserNotFound)
    mockRepo.On("GetByEmail", ctx, "new@example.com").Return(nil, user.ErrUserNotFound)
    mockRepo.On("Save", ctx, mock.AnythingOfType("*user.User")).Return(nil)
    
    u, err := svc.Register(ctx, "newuser", "password", "new@example.com", "Name")
    
    assert.NoError(t, err)
    assert.NotNil(t, u)
    assert.Equal(t, "newuser", u.Username)
    assert.NotEmpty(t, u.PasswordHash)
    mockRepo.AssertExpectations(t)
}

func TestUserService_Login(t *testing.T) {
    mockRepo := new(MockRepository)
    svc := user.NewService(mockRepo, "secret")
    ctx := context.Background()
    
    hashedPwd, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
    existingUser := &user.User{ID: "1", Username: "user", PasswordHash: string(hashedPwd)}
    
    mockRepo.On("GetByUsername", ctx, "user").Return(existingUser, nil)
    
    token, err := svc.Login(ctx, "user", "password")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
    mockRepo.AssertExpectations(t)
}

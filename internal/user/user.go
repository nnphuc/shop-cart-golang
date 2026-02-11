package user

import (
	"context"
	"errors"
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // Never return password hash
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUsernameTaken     = errors.New("username already taken")
    ErrEmailTaken        = errors.New("email already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Repository interface {
	Get(ctx context.Context, id string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Save(ctx context.Context, user *User) error
}

type Service interface {
	Register(ctx context.Context, username, password, email, fullName string) (*User, error)
	Login(ctx context.Context, username, password string) (string, error) // Returns JWT token
	GetProfile(ctx context.Context, id string) (*User, error)
    UpdateProfile(ctx context.Context, id, fullName, email string) (*User, error)
    ChangePassword(ctx context.Context, id, oldPassword, newPassword string) error
}

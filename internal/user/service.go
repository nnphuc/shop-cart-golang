package user

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo       Repository
	jwtSecret  []byte
}

func NewService(repo Repository, secret string) Service {
	return &userService{
		repo:      repo,
		jwtSecret: []byte(secret),
	}
}

func (s *userService) Register(ctx context.Context, username, password, email, fullName string) (*User, error) {
	// Check if exists
	if _, err := s.repo.GetByUsername(ctx, username); err == nil {
		return nil, ErrUsernameTaken
	}
    if _, err := s.repo.GetByEmail(ctx, email); err == nil {
        return nil, ErrEmailTaken
    }

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		ID:           uuid.New().String(),
		Username:     username,
		PasswordHash: string(hashedBytes),
		Email:        email,
		FullName:     fullName,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *userService) GetProfile(ctx context.Context, id string) (*User, error) {
	return s.repo.Get(ctx, id)
}

func (s *userService) UpdateProfile(ctx context.Context, id, fullName, email string) (*User, error) {
    user, err := s.repo.Get(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Check if email taken by distinct user?
    if email != user.Email {
        if existing, err := s.repo.GetByEmail(ctx, email); err == nil && existing.ID != id {
            return nil, ErrEmailTaken
        }
    }
    
    user.FullName = fullName
    user.Email = email
    user.UpdatedAt = time.Now()
    
    if err := s.repo.Save(ctx, user); err != nil {
        return nil, err
    }
    
    return user, nil
}

func (s *userService) ChangePassword(ctx context.Context, id, oldPassword, newPassword string) error {
    user, err := s.repo.Get(ctx, id)
    if err != nil {
        return err
    }
    
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
        return ErrInvalidCredentials
    }
    
    hashedBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    
    user.PasswordHash = string(hashedBytes)
    user.UpdatedAt = time.Now()
    
    return s.repo.Save(ctx, user)
}

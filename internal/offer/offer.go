package offer

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Offer struct {
	ID             string    `json:"id"`
	Code           string    `json:"code"`
	DiscountAmount float64   `json:"discount_amount"`
	ValidFrom      time.Time `json:"valid_from"`
	ValidTo        time.Time `json:"valid_to"`
    IsPercentage   bool      `json:"is_percentage"` // e.g. 10% or $10
}

var (
	ErrOfferNotFound = errors.New("offer not found")
	ErrOfferExpired  = errors.New("offer expired")
)

type Repository interface {
	GetByCode(ctx context.Context, code string) (*Offer, error)
	Save(ctx context.Context, offer *Offer) error
}

type Service interface {
	ValidateOffer(ctx context.Context, code string) (*Offer, error)
	CreateOffer(ctx context.Context, code string, amount float64, isPercentage bool, validTo time.Time) (*Offer, error)
}

// Implementation

type offerService struct {
    repo Repository
}

func NewService(repo Repository) Service {
    return &offerService{repo: repo}
}

func (s *offerService) ValidateOffer(ctx context.Context, code string) (*Offer, error) {
    offer, err := s.repo.GetByCode(ctx, code)
    if err != nil {
        return nil, err
    }
    
    now := time.Now()
    if now.Before(offer.ValidFrom) || now.After(offer.ValidTo) {
        return nil, ErrOfferExpired
    }
    
    return offer, nil
}

func (s *offerService) CreateOffer(ctx context.Context, code string, amount float64, isPercentage bool, validTo time.Time) (*Offer, error) {
    offer := &Offer{
        ID:             uuid.New().String(),
        Code:           code,
        DiscountAmount: amount,
        IsPercentage:   isPercentage,
        ValidFrom:      time.Now(),
        ValidTo:        validTo,
    }
    if err := s.repo.Save(ctx, offer); err != nil {
        return nil, err
    }
    return offer, nil
}

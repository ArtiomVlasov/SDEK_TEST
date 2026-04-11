package publicwishlist

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrWishlistNotFound = errors.New("wishlist not found")
	ErrItemNotFound     = errors.New("wishlist item not found")
	ErrAlreadyReserved  = errors.New("wishlist item already reserved")
)

type Wishlist struct {
	ID          int64
	EventName   string
	Description string
	EventDate   time.Time
	Items       []Item
}

type Item struct {
	ID          int64
	Name        string
	Description string
	ProductURL  string
	Priority    int
	IsReserved  bool
	ReservedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Repository interface {
	GetByToken(ctx context.Context, token string) (Wishlist, error)
	ReserveItem(ctx context.Context, token string, itemID int64) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetByToken(ctx context.Context, token string) (Wishlist, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return Wishlist{}, fmt.Errorf("%w: token is required", ErrInvalidInput)
	}

	return s.repo.GetByToken(ctx, token)
}

func (s *Service) ReserveItem(ctx context.Context, token string, itemID int64) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("%w: token is required", ErrInvalidInput)
	}

	if itemID <= 0 {
		return fmt.Errorf("%w: item id must be a positive integer", ErrInvalidInput)
	}

	return s.repo.ReserveItem(ctx, token, itemID)
}

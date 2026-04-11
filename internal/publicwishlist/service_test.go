package publicwishlist

import (
	"context"
	"errors"
	"testing"
)

type publicWishlistRepoStub struct {
	getByTokenFn  func(ctx context.Context, token string) (Wishlist, error)
	reserveItemFn func(ctx context.Context, token string, itemID int64) error
}

func (s publicWishlistRepoStub) GetByToken(ctx context.Context, token string) (Wishlist, error) {
	return s.getByTokenFn(ctx, token)
}

func (s publicWishlistRepoStub) ReserveItem(ctx context.Context, token string, itemID int64) error {
	return s.reserveItemFn(ctx, token, itemID)
}

func TestServiceGetByTokenTrimsValue(t *testing.T) {
	t.Parallel()

	var capturedToken string
	service := NewService(publicWishlistRepoStub{
		getByTokenFn: func(ctx context.Context, token string) (Wishlist, error) {
			capturedToken = token
			return Wishlist{ID: 1}, nil
		},
		reserveItemFn: func(ctx context.Context, token string, itemID int64) error {
			return nil
		},
	})

	_, err := service.GetByToken(context.Background(), "  token-123  ")
	if err != nil {
		t.Fatalf("GetByToken() error = %v", err)
	}

	if capturedToken != "token-123" {
		t.Fatalf("expected trimmed token, got %q", capturedToken)
	}
}

func TestServiceReserveItemInvalidInput(t *testing.T) {
	t.Parallel()

	service := NewService(publicWishlistRepoStub{
		getByTokenFn: func(ctx context.Context, token string) (Wishlist, error) { return Wishlist{}, nil },
		reserveItemFn: func(ctx context.Context, token string, itemID int64) error {
			return nil
		},
	})

	err := service.ReserveItem(context.Background(), " ", 0)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceReserveItemPropagatesConflict(t *testing.T) {
	t.Parallel()

	service := NewService(publicWishlistRepoStub{
		getByTokenFn: func(ctx context.Context, token string) (Wishlist, error) { return Wishlist{}, nil },
		reserveItemFn: func(ctx context.Context, token string, itemID int64) error {
			return ErrAlreadyReserved
		},
	})

	err := service.ReserveItem(context.Background(), "token", 10)
	if !errors.Is(err, ErrAlreadyReserved) {
		t.Fatalf("expected ErrAlreadyReserved, got %v", err)
	}
}

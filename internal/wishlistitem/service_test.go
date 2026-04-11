package wishlistitem

import (
	"context"
	"errors"
	"testing"
)

type wishlistItemRepoStub struct {
	createFn         func(ctx context.Context, input CreateParams) (Item, error)
	listByWishlistFn func(ctx context.Context, wishlistID, userID int64) ([]Item, error)
	getByIDFn        func(ctx context.Context, wishlistID, itemID, userID int64) (Item, error)
	updateFn         func(ctx context.Context, input UpdateParams) (Item, error)
	deleteFn         func(ctx context.Context, wishlistID, itemID, userID int64) error
}

func (s wishlistItemRepoStub) Create(ctx context.Context, input CreateParams) (Item, error) {
	return s.createFn(ctx, input)
}

func (s wishlistItemRepoStub) ListByWishlist(ctx context.Context, wishlistID, userID int64) ([]Item, error) {
	return s.listByWishlistFn(ctx, wishlistID, userID)
}

func (s wishlistItemRepoStub) GetByID(ctx context.Context, wishlistID, itemID, userID int64) (Item, error) {
	return s.getByIDFn(ctx, wishlistID, itemID, userID)
}

func (s wishlistItemRepoStub) Update(ctx context.Context, input UpdateParams) (Item, error) {
	return s.updateFn(ctx, input)
}

func (s wishlistItemRepoStub) Delete(ctx context.Context, wishlistID, itemID, userID int64) error {
	return s.deleteFn(ctx, wishlistID, itemID, userID)
}

func TestServiceCreateSuccess(t *testing.T) {
	t.Parallel()

	var captured CreateParams
	service := NewService(wishlistItemRepoStub{
		createFn: func(ctx context.Context, input CreateParams) (Item, error) {
			captured = input
			return Item{ID: 1, Name: input.Name, ProductURL: input.ProductURL, Priority: input.Priority}, nil
		},
		listByWishlistFn: func(ctx context.Context, wishlistID, userID int64) ([]Item, error) { return nil, nil },
		getByIDFn:        func(ctx context.Context, wishlistID, itemID, userID int64) (Item, error) { return Item{}, nil },
		updateFn:         func(ctx context.Context, input UpdateParams) (Item, error) { return Item{}, nil },
		deleteFn:         func(ctx context.Context, wishlistID, itemID, userID int64) error { return nil },
	})

	_, err := service.Create(context.Background(), CreateInput{
		WishlistID:  5,
		UserID:      7,
		Name:        "  Lego Set ",
		Description: "  Star Wars ",
		ProductURL:  "https://example.com/lego",
		Priority:    5,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if captured.Name != "Lego Set" {
		t.Fatalf("expected trimmed name, got %q", captured.Name)
	}
	if captured.Description != "Star Wars" {
		t.Fatalf("expected trimmed description, got %q", captured.Description)
	}
	if captured.Priority != 5 {
		t.Fatalf("expected priority 5, got %d", captured.Priority)
	}
}

func TestServiceCreateInvalidURL(t *testing.T) {
	t.Parallel()

	service := NewService(wishlistItemRepoStub{
		createFn:         func(ctx context.Context, input CreateParams) (Item, error) { return Item{}, nil },
		listByWishlistFn: func(ctx context.Context, wishlistID, userID int64) ([]Item, error) { return nil, nil },
		getByIDFn:        func(ctx context.Context, wishlistID, itemID, userID int64) (Item, error) { return Item{}, nil },
		updateFn:         func(ctx context.Context, input UpdateParams) (Item, error) { return Item{}, nil },
		deleteFn:         func(ctx context.Context, wishlistID, itemID, userID int64) error { return nil },
	})

	_, err := service.Create(context.Background(), CreateInput{
		WishlistID: 1,
		UserID:     1,
		Name:       "Phone",
		ProductURL: "ftp://example.com/item",
		Priority:   3,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

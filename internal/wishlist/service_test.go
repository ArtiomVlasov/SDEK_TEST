package wishlist

import (
	"context"
	"errors"
	"testing"
	"time"
)

type wishlistRepoStub struct {
	createFn       func(ctx context.Context, input CreateParams) (Wishlist, error)
	listByUserIDFn func(ctx context.Context, userID int64) ([]Wishlist, error)
	getByIDFn      func(ctx context.Context, id, userID int64) (Wishlist, error)
	updateFn       func(ctx context.Context, input UpdateParams) (Wishlist, error)
	deleteFn       func(ctx context.Context, id, userID int64) error
}

func (s wishlistRepoStub) Create(ctx context.Context, input CreateParams) (Wishlist, error) {
	return s.createFn(ctx, input)
}

func (s wishlistRepoStub) ListByUserID(ctx context.Context, userID int64) ([]Wishlist, error) {
	return s.listByUserIDFn(ctx, userID)
}

func (s wishlistRepoStub) GetByID(ctx context.Context, id, userID int64) (Wishlist, error) {
	return s.getByIDFn(ctx, id, userID)
}

func (s wishlistRepoStub) Update(ctx context.Context, input UpdateParams) (Wishlist, error) {
	return s.updateFn(ctx, input)
}

func (s wishlistRepoStub) Delete(ctx context.Context, id, userID int64) error {
	return s.deleteFn(ctx, id, userID)
}

func TestServiceCreateSuccess(t *testing.T) {
	t.Parallel()

	var capturedInput CreateParams
	service := NewServiceWithTokenGenerator(
		wishlistRepoStub{
			createFn: func(ctx context.Context, input CreateParams) (Wishlist, error) {
				capturedInput = input
				return Wishlist{
					ID:          10,
					UserID:      input.UserID,
					PublicToken: input.PublicToken,
					EventName:   input.EventName,
					Description: input.Description,
					EventDate:   input.EventDate,
				}, nil
			},
			listByUserIDFn: func(ctx context.Context, userID int64) ([]Wishlist, error) { return nil, nil },
			getByIDFn:      func(ctx context.Context, id, userID int64) (Wishlist, error) { return Wishlist{}, nil },
			updateFn:       func(ctx context.Context, input UpdateParams) (Wishlist, error) { return Wishlist{}, nil },
			deleteFn:       func(ctx context.Context, id, userID int64) error { return nil },
		},
		func() (string, error) {
			return "public-token", nil
		},
	)

	eventDate := time.Date(2026, 12, 20, 14, 30, 0, 0, time.FixedZone("UTC+7", 7*3600))
	result, err := service.Create(context.Background(), CreateInput{
		UserID:      7,
		EventName:   "  Birthday  ",
		Description: "  Gifts  ",
		EventDate:   eventDate,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if capturedInput.PublicToken != "public-token" {
		t.Fatalf("expected generated public token to be passed to repo")
	}
	if capturedInput.EventName != "Birthday" {
		t.Fatalf("expected trimmed event name, got %q", capturedInput.EventName)
	}
	if capturedInput.Description != "Gifts" {
		t.Fatalf("expected trimmed description, got %q", capturedInput.Description)
	}
	if capturedInput.EventDate.Hour() != 0 || capturedInput.EventDate.Location() != time.UTC {
		t.Fatalf("expected normalized UTC date, got %v", capturedInput.EventDate)
	}
	if result.PublicToken != "public-token" {
		t.Fatalf("expected public token in result, got %q", result.PublicToken)
	}
}

func TestServiceCreateInvalidInput(t *testing.T) {
	t.Parallel()

	service := NewServiceWithTokenGenerator(
		wishlistRepoStub{
			createFn:       func(ctx context.Context, input CreateParams) (Wishlist, error) { return Wishlist{}, nil },
			listByUserIDFn: func(ctx context.Context, userID int64) ([]Wishlist, error) { return nil, nil },
			getByIDFn:      func(ctx context.Context, id, userID int64) (Wishlist, error) { return Wishlist{}, nil },
			updateFn:       func(ctx context.Context, input UpdateParams) (Wishlist, error) { return Wishlist{}, nil },
			deleteFn:       func(ctx context.Context, id, userID int64) error { return nil },
		},
		func() (string, error) { return "token", nil },
	)

	_, err := service.Create(context.Background(), CreateInput{
		UserID:      7,
		EventName:   " ",
		Description: "desc",
		EventDate:   time.Time{},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

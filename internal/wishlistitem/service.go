package wishlistitem

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrWishlistNotFound = errors.New("wishlist not found")
	ErrItemNotFound     = errors.New("wishlist item not found")
)

type Item struct {
	ID          int64
	WishlistID  int64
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
	Create(ctx context.Context, input CreateParams) (Item, error)
	ListByWishlist(ctx context.Context, wishlistID, userID int64) ([]Item, error)
	GetByID(ctx context.Context, wishlistID, itemID, userID int64) (Item, error)
	Update(ctx context.Context, input UpdateParams) (Item, error)
	Delete(ctx context.Context, wishlistID, itemID, userID int64) error
}

type Service struct {
	repo Repository
}

type CreateInput struct {
	WishlistID  int64
	UserID      int64
	Name        string
	Description string
	ProductURL  string
	Priority    int
}

type UpdateInput struct {
	ID          int64
	WishlistID  int64
	UserID      int64
	Name        string
	Description string
	ProductURL  string
	Priority    int
}

type CreateParams struct {
	WishlistID  int64
	Name        string
	Description string
	ProductURL  string
	Priority    int
	UserID      int64
}

type UpdateParams struct {
	ID          int64
	WishlistID  int64
	Name        string
	Description string
	ProductURL  string
	Priority    int
	UserID      int64
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Item, error) {
	name, description, productURL, priority, err := validateInput(input.Name, input.Description, input.ProductURL, input.Priority)
	if err != nil {
		return Item{}, err
	}

	return s.repo.Create(ctx, CreateParams{
		WishlistID:  input.WishlistID,
		Name:        name,
		Description: description,
		ProductURL:  productURL,
		Priority:    priority,
		UserID:      input.UserID,
	})
}

func (s *Service) ListByWishlist(ctx context.Context, wishlistID, userID int64) ([]Item, error) {
	return s.repo.ListByWishlist(ctx, wishlistID, userID)
}

func (s *Service) GetByID(ctx context.Context, wishlistID, itemID, userID int64) (Item, error) {
	return s.repo.GetByID(ctx, wishlistID, itemID, userID)
}

func (s *Service) Update(ctx context.Context, input UpdateInput) (Item, error) {
	name, description, productURL, priority, err := validateInput(input.Name, input.Description, input.ProductURL, input.Priority)
	if err != nil {
		return Item{}, err
	}

	return s.repo.Update(ctx, UpdateParams{
		ID:          input.ID,
		WishlistID:  input.WishlistID,
		Name:        name,
		Description: description,
		ProductURL:  productURL,
		Priority:    priority,
		UserID:      input.UserID,
	})
}

func (s *Service) Delete(ctx context.Context, wishlistID, itemID, userID int64) error {
	return s.repo.Delete(ctx, wishlistID, itemID, userID)
}

func validateInput(name, description, productURL string, priority int) (string, string, string, int, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	productURL = strings.TrimSpace(productURL)

	if name == "" {
		return "", "", "", 0, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	if priority < 1 || priority > 5 {
		return "", "", "", 0, fmt.Errorf("%w: priority must be between 1 and 5", ErrInvalidInput)
	}

	if productURL != "" {
		parsedURL, err := url.ParseRequestURI(productURL)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
			return "", "", "", 0, fmt.Errorf("%w: product_url must be a valid http or https URL", ErrInvalidInput)
		}
	}

	return name, description, productURL, priority, nil
}

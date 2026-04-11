package wishlist

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("wishlist not found")
)

type Wishlist struct {
	ID          int64
	UserID      int64
	PublicToken string
	EventName   string
	Description string
	EventDate   time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Repository interface {
	Create(ctx context.Context, input CreateParams) (Wishlist, error)
	ListByUserID(ctx context.Context, userID int64) ([]Wishlist, error)
	GetByID(ctx context.Context, id, userID int64) (Wishlist, error)
	Update(ctx context.Context, input UpdateParams) (Wishlist, error)
	Delete(ctx context.Context, id, userID int64) error
}

type TokenGenerator func() (string, error)

type Service struct {
	repo           Repository
	tokenGenerator TokenGenerator
}

type CreateInput struct {
	UserID      int64
	EventName   string
	Description string
	EventDate   time.Time
}

type UpdateInput struct {
	ID          int64
	UserID      int64
	EventName   string
	Description string
	EventDate   time.Time
}

type CreateParams struct {
	UserID      int64
	PublicToken string
	EventName   string
	Description string
	EventDate   time.Time
}

type UpdateParams struct {
	ID          int64
	UserID      int64
	EventName   string
	Description string
	EventDate   time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:           repo,
		tokenGenerator: GeneratePublicToken,
	}
}

func NewServiceWithTokenGenerator(repo Repository, tokenGenerator TokenGenerator) *Service {
	return &Service{
		repo:           repo,
		tokenGenerator: tokenGenerator,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Wishlist, error) {
	eventName, description, eventDate, err := validateInput(input.EventName, input.Description, input.EventDate)
	if err != nil {
		return Wishlist{}, err
	}

	token, err := s.tokenGenerator()
	if err != nil {
		return Wishlist{}, fmt.Errorf("generate public token: %w", err)
	}

	return s.repo.Create(ctx, CreateParams{
		UserID:      input.UserID,
		PublicToken: token,
		EventName:   eventName,
		Description: description,
		EventDate:   eventDate,
	})
}

func (s *Service) ListByUserID(ctx context.Context, userID int64) ([]Wishlist, error) {
	return s.repo.ListByUserID(ctx, userID)
}

func (s *Service) GetByID(ctx context.Context, id, userID int64) (Wishlist, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *Service) Update(ctx context.Context, input UpdateInput) (Wishlist, error) {
	eventName, description, eventDate, err := validateInput(input.EventName, input.Description, input.EventDate)
	if err != nil {
		return Wishlist{}, err
	}

	return s.repo.Update(ctx, UpdateParams{
		ID:          input.ID,
		UserID:      input.UserID,
		EventName:   eventName,
		Description: description,
		EventDate:   eventDate,
	})
}

func (s *Service) Delete(ctx context.Context, id, userID int64) error {
	return s.repo.Delete(ctx, id, userID)
}

func validateInput(eventName, description string, eventDate time.Time) (string, string, time.Time, error) {
	eventName = strings.TrimSpace(eventName)
	description = strings.TrimSpace(description)

	if eventName == "" {
		return "", "", time.Time{}, fmt.Errorf("%w: event_name is required", ErrInvalidInput)
	}

	if eventDate.IsZero() {
		return "", "", time.Time{}, fmt.Errorf("%w: event_date is required", ErrInvalidInput)
	}

	return eventName, description, normalizeDate(eventDate), nil
}

func normalizeDate(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func GeneratePublicToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidInput       = errors.New("invalid input")
	ErrUnauthorized       = errors.New("unauthorized")
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserStore interface {
	Create(ctx context.Context, email, passwordHash string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetByID(ctx context.Context, id int64) (User, error)
}

type TokenManager interface {
	Generate(userID int64, email string) (string, error)
	Parse(token string) (Identity, error)
}

type Service struct {
	users  UserStore
	tokens TokenManager
}

type RegisterInput struct {
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthResult struct {
	Token string
	User  User
}

func NewService(users UserStore, tokens TokenManager) *Service {
	return &Service{
		users:  users,
		tokens: tokens,
	}
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email, password, err := normalizeCredentials(input.Email, input.Password)
	if err != nil {
		return AuthResult{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, email, string(passwordHash))
	if err != nil {
		return AuthResult{}, err
	}

	token, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate token: %w", err)
	}

	return AuthResult{
		Token: token,
		User:  sanitizeUser(user),
	}, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	email, password, err := normalizeCredentials(input.Email, input.Password)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return AuthResult{}, ErrInvalidCredentials
		}

		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate token: %w", err)
	}

	return AuthResult{
		Token: token,
		User:  sanitizeUser(user),
	}, nil
}

func (s *Service) CurrentUser(ctx context.Context, userID int64) (User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			return User{}, ErrUnauthorized
		}

		return User{}, err
	}

	return sanitizeUser(user), nil
}

func normalizeCredentials(email, password string) (string, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" || strings.TrimSpace(password) == "" {
		return "", "", fmt.Errorf("%w: email and password are required", ErrInvalidInput)
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return "", "", fmt.Errorf("%w: email is invalid", ErrInvalidInput)
	}

	if len(password) < 8 {
		return "", "", fmt.Errorf("%w: password must be at least 8 characters long", ErrInvalidInput)
	}

	return email, password, nil
}

func sanitizeUser(user User) User {
	user.PasswordHash = ""
	return user
}

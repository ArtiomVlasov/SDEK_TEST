package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type authUserStoreStub struct {
	createFn     func(ctx context.Context, email, passwordHash string) (User, error)
	getByEmailFn func(ctx context.Context, email string) (User, error)
	getByIDFn    func(ctx context.Context, id int64) (User, error)
}

func (s authUserStoreStub) Create(ctx context.Context, email, passwordHash string) (User, error) {
	return s.createFn(ctx, email, passwordHash)
}

func (s authUserStoreStub) GetByEmail(ctx context.Context, email string) (User, error) {
	return s.getByEmailFn(ctx, email)
}

func (s authUserStoreStub) GetByID(ctx context.Context, id int64) (User, error) {
	return s.getByIDFn(ctx, id)
}

type tokenManagerStub struct {
	generateFn func(userID int64, email string) (string, error)
	parseFn    func(token string) (Identity, error)
}

func (s tokenManagerStub) Generate(userID int64, email string) (string, error) {
	return s.generateFn(userID, email)
}

func (s tokenManagerStub) Parse(token string) (Identity, error) {
	if s.parseFn == nil {
		return Identity{}, nil
	}

	return s.parseFn(token)
}

func TestServiceRegisterSuccess(t *testing.T) {
	t.Parallel()

	var capturedEmail string
	var capturedPasswordHash string

	service := NewService(
		authUserStoreStub{
			createFn: func(ctx context.Context, email, passwordHash string) (User, error) {
				capturedEmail = email
				capturedPasswordHash = passwordHash

				return User{
					ID:           42,
					Email:        email,
					PasswordHash: passwordHash,
					CreatedAt:    time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC),
					UpdatedAt:    time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC),
				}, nil
			},
			getByEmailFn: func(ctx context.Context, email string) (User, error) {
				return User{}, nil
			},
			getByIDFn: func(ctx context.Context, id int64) (User, error) {
				return User{}, nil
			},
		},
		tokenManagerStub{
			generateFn: func(userID int64, email string) (string, error) {
				if userID != 42 {
					t.Fatalf("unexpected user id passed to token manager: %d", userID)
				}
				if email != "user@example.com" {
					t.Fatalf("unexpected email passed to token manager: %s", email)
				}
				return "jwt-token", nil
			},
		},
	)

	result, err := service.Register(context.Background(), RegisterInput{
		Email:    "  USER@example.com  ",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if capturedEmail != "user@example.com" {
		t.Fatalf("expected normalized email, got %q", capturedEmail)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(capturedPasswordHash), []byte("secret123")); err != nil {
		t.Fatalf("expected password hash to match original password: %v", err)
	}

	if result.Token != "jwt-token" {
		t.Fatalf("expected token jwt-token, got %q", result.Token)
	}

	if result.User.PasswordHash != "" {
		t.Fatalf("expected password hash to be stripped from response")
	}
}

func TestServiceLoginInvalidPassword(t *testing.T) {
	t.Parallel()

	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	service := NewService(
		authUserStoreStub{
			createFn: func(ctx context.Context, email, passwordHash string) (User, error) {
				return User{}, nil
			},
			getByEmailFn: func(ctx context.Context, email string) (User, error) {
				return User{
					ID:           1,
					Email:        email,
					PasswordHash: string(hash),
				}, nil
			},
			getByIDFn: func(ctx context.Context, id int64) (User, error) {
				return User{}, nil
			},
		},
		tokenManagerStub{
			generateFn: func(userID int64, email string) (string, error) {
				return "unexpected", nil
			},
		},
	)

	_, err = service.Login(context.Background(), LoginInput{
		Email:    "user@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestServiceRegisterInvalidInput(t *testing.T) {
	t.Parallel()

	service := NewService(
		authUserStoreStub{
			createFn: func(ctx context.Context, email, passwordHash string) (User, error) {
				return User{}, nil
			},
			getByEmailFn: func(ctx context.Context, email string) (User, error) {
				return User{}, nil
			},
			getByIDFn: func(ctx context.Context, id int64) (User, error) {
				return User{}, nil
			},
		},
		tokenManagerStub{
			generateFn: func(userID int64, email string) (string, error) {
				return "token", nil
			},
		},
	)

	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "bad-email",
		Password: "123",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

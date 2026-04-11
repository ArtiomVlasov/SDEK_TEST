package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wishlist-api/internal/wishlist"
)

type WishlistRepository struct {
	db *pgxpool.Pool
}

func NewWishlistRepository(db *pgxpool.Pool) *WishlistRepository {
	return &WishlistRepository{db: db}
}

func (r *WishlistRepository) Create(ctx context.Context, input wishlist.CreateParams) (wishlist.Wishlist, error) {
	const query = `
		INSERT INTO wishlists (user_id, public_token, event_name, description, event_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, public_token, event_name, description, event_date, created_at, updated_at`

	var entity wishlist.Wishlist
	err := r.db.QueryRow(
		ctx,
		query,
		input.UserID,
		input.PublicToken,
		input.EventName,
		input.Description,
		input.EventDate,
	).Scan(
		&entity.ID,
		&entity.UserID,
		&entity.PublicToken,
		&entity.EventName,
		&entity.Description,
		&entity.EventDate,
		&entity.CreatedAt,
		&entity.UpdatedAt,
	)
	if err != nil {
		return wishlist.Wishlist{}, fmt.Errorf("create wishlist: %w", err)
	}

	return entity, nil
}

func (r *WishlistRepository) ListByUserID(ctx context.Context, userID int64) ([]wishlist.Wishlist, error) {
	const query = `
		SELECT id, user_id, public_token, event_name, description, event_date, created_at, updated_at
		FROM wishlists
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	defer rows.Close()

	var result []wishlist.Wishlist
	for rows.Next() {
		var entity wishlist.Wishlist
		if err := rows.Scan(
			&entity.ID,
			&entity.UserID,
			&entity.PublicToken,
			&entity.EventName,
			&entity.Description,
			&entity.EventDate,
			&entity.CreatedAt,
			&entity.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan wishlist: %w", err)
		}

		result = append(result, entity)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wishlists: %w", err)
	}

	return result, nil
}

func (r *WishlistRepository) GetByID(ctx context.Context, id, userID int64) (wishlist.Wishlist, error) {
	const query = `
		SELECT id, user_id, public_token, event_name, description, event_date, created_at, updated_at
		FROM wishlists
		WHERE id = $1 AND user_id = $2`

	var entity wishlist.Wishlist
	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&entity.ID,
		&entity.UserID,
		&entity.PublicToken,
		&entity.EventName,
		&entity.Description,
		&entity.EventDate,
		&entity.CreatedAt,
		&entity.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wishlist.Wishlist{}, wishlist.ErrNotFound
		}

		return wishlist.Wishlist{}, fmt.Errorf("get wishlist: %w", err)
	}

	return entity, nil
}

func (r *WishlistRepository) Update(ctx context.Context, input wishlist.UpdateParams) (wishlist.Wishlist, error) {
	const query = `
		UPDATE wishlists
		SET event_name = $3, description = $4, event_date = $5, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, public_token, event_name, description, event_date, created_at, updated_at`

	var entity wishlist.Wishlist
	err := r.db.QueryRow(
		ctx,
		query,
		input.ID,
		input.UserID,
		input.EventName,
		input.Description,
		input.EventDate,
	).Scan(
		&entity.ID,
		&entity.UserID,
		&entity.PublicToken,
		&entity.EventName,
		&entity.Description,
		&entity.EventDate,
		&entity.CreatedAt,
		&entity.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wishlist.Wishlist{}, wishlist.ErrNotFound
		}

		return wishlist.Wishlist{}, fmt.Errorf("update wishlist: %w", err)
	}

	return entity, nil
}

func (r *WishlistRepository) Delete(ctx context.Context, id, userID int64) error {
	const query = `DELETE FROM wishlists WHERE id = $1 AND user_id = $2`

	commandTag, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete wishlist: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return wishlist.ErrNotFound
	}

	return nil
}

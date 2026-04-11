package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wishlist-api/internal/wishlistitem"
)

type WishlistItemRepository struct {
	db *pgxpool.Pool
}

func NewWishlistItemRepository(db *pgxpool.Pool) *WishlistItemRepository {
	return &WishlistItemRepository{db: db}
}

func (r *WishlistItemRepository) Create(ctx context.Context, input wishlistitem.CreateParams) (wishlistitem.Item, error) {
	if err := r.ensureWishlistOwned(ctx, input.WishlistID, input.UserID); err != nil {
		return wishlistitem.Item{}, err
	}

	const query = `
		INSERT INTO wishlist_items (wishlist_id, name, description, product_url, priority)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, wishlist_id, name, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at`

	var item wishlistitem.Item
	err := r.db.QueryRow(
		ctx,
		query,
		input.WishlistID,
		input.Name,
		input.Description,
		input.ProductURL,
		input.Priority,
	).Scan(
		&item.ID,
		&item.WishlistID,
		&item.Name,
		&item.Description,
		&item.ProductURL,
		&item.Priority,
		&item.IsReserved,
		&item.ReservedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return wishlistitem.Item{}, fmt.Errorf("create wishlist item: %w", err)
	}

	return item, nil
}

func (r *WishlistItemRepository) ListByWishlist(ctx context.Context, wishlistID, userID int64) ([]wishlistitem.Item, error) {
	if err := r.ensureWishlistOwned(ctx, wishlistID, userID); err != nil {
		return nil, err
	}

	const query = `
		SELECT id, wishlist_id, name, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at
		FROM wishlist_items
		WHERE wishlist_id = $1
		ORDER BY priority DESC, created_at DESC, id DESC`

	rows, err := r.db.Query(ctx, query, wishlistID)
	if err != nil {
		return nil, fmt.Errorf("list wishlist items: %w", err)
	}
	defer rows.Close()

	var items []wishlistitem.Item
	for rows.Next() {
		var item wishlistitem.Item
		if err := rows.Scan(
			&item.ID,
			&item.WishlistID,
			&item.Name,
			&item.Description,
			&item.ProductURL,
			&item.Priority,
			&item.IsReserved,
			&item.ReservedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan wishlist item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wishlist items: %w", err)
	}

	return items, nil
}

func (r *WishlistItemRepository) GetByID(ctx context.Context, wishlistID, itemID, userID int64) (wishlistitem.Item, error) {
	if err := r.ensureWishlistOwned(ctx, wishlistID, userID); err != nil {
		return wishlistitem.Item{}, err
	}

	const query = `
		SELECT id, wishlist_id, name, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at
		FROM wishlist_items
		WHERE id = $1 AND wishlist_id = $2`

	var item wishlistitem.Item
	err := r.db.QueryRow(ctx, query, itemID, wishlistID).Scan(
		&item.ID,
		&item.WishlistID,
		&item.Name,
		&item.Description,
		&item.ProductURL,
		&item.Priority,
		&item.IsReserved,
		&item.ReservedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wishlistitem.Item{}, wishlistitem.ErrItemNotFound
		}

		return wishlistitem.Item{}, fmt.Errorf("get wishlist item: %w", err)
	}

	return item, nil
}

func (r *WishlistItemRepository) Update(ctx context.Context, input wishlistitem.UpdateParams) (wishlistitem.Item, error) {
	if err := r.ensureWishlistOwned(ctx, input.WishlistID, input.UserID); err != nil {
		return wishlistitem.Item{}, err
	}

	const query = `
		UPDATE wishlist_items
		SET name = $3, description = $4, product_url = $5, priority = $6, updated_at = NOW()
		WHERE id = $1 AND wishlist_id = $2
		RETURNING id, wishlist_id, name, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at`

	var item wishlistitem.Item
	err := r.db.QueryRow(
		ctx,
		query,
		input.ID,
		input.WishlistID,
		input.Name,
		input.Description,
		input.ProductURL,
		input.Priority,
	).Scan(
		&item.ID,
		&item.WishlistID,
		&item.Name,
		&item.Description,
		&item.ProductURL,
		&item.Priority,
		&item.IsReserved,
		&item.ReservedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wishlistitem.Item{}, wishlistitem.ErrItemNotFound
		}

		return wishlistitem.Item{}, fmt.Errorf("update wishlist item: %w", err)
	}

	return item, nil
}

func (r *WishlistItemRepository) Delete(ctx context.Context, wishlistID, itemID, userID int64) error {
	if err := r.ensureWishlistOwned(ctx, wishlistID, userID); err != nil {
		return err
	}

	const query = `DELETE FROM wishlist_items WHERE id = $1 AND wishlist_id = $2`

	commandTag, err := r.db.Exec(ctx, query, itemID, wishlistID)
	if err != nil {
		return fmt.Errorf("delete wishlist item: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return wishlistitem.ErrItemNotFound
	}

	return nil
}

func (r *WishlistItemRepository) ensureWishlistOwned(ctx context.Context, wishlistID, userID int64) error {
	const query = `SELECT 1 FROM wishlists WHERE id = $1 AND user_id = $2`

	var exists int
	err := r.db.QueryRow(ctx, query, wishlistID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wishlistitem.ErrWishlistNotFound
		}

		return fmt.Errorf("check wishlist ownership: %w", err)
	}

	return nil
}

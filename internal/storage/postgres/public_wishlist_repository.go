package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wishlist-api/internal/publicwishlist"
)

type PublicWishlistRepository struct {
	db *pgxpool.Pool
}

func NewPublicWishlistRepository(db *pgxpool.Pool) *PublicWishlistRepository {
	return &PublicWishlistRepository{db: db}
}

func (r *PublicWishlistRepository) GetByToken(ctx context.Context, token string) (publicwishlist.Wishlist, error) {
	const wishlistQuery = `
		SELECT id, event_name, description, event_date
		FROM wishlists
		WHERE public_token = $1`

	var wishlist publicwishlist.Wishlist
	err := r.db.QueryRow(ctx, wishlistQuery, token).Scan(
		&wishlist.ID,
		&wishlist.EventName,
		&wishlist.Description,
		&wishlist.EventDate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return publicwishlist.Wishlist{}, publicwishlist.ErrWishlistNotFound
		}

		return publicwishlist.Wishlist{}, fmt.Errorf("get public wishlist: %w", err)
	}

	const itemsQuery = `
		SELECT id, name, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at
		FROM wishlist_items
		WHERE wishlist_id = $1
		ORDER BY priority DESC, created_at DESC, id DESC`

	rows, err := r.db.Query(ctx, itemsQuery, wishlist.ID)
	if err != nil {
		return publicwishlist.Wishlist{}, fmt.Errorf("list public wishlist items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item publicwishlist.Item

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.ProductURL,
			&item.Priority,
			&item.IsReserved,
			&item.ReservedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return publicwishlist.Wishlist{}, fmt.Errorf("scan public wishlist item: %w", err)
		}

		wishlist.Items = append(wishlist.Items, item)
	}

	if err := rows.Err(); err != nil {
		return publicwishlist.Wishlist{}, fmt.Errorf("iterate public wishlist items: %w", err)
	}

	return wishlist, nil
}

func (r *PublicWishlistRepository) ReserveItem(ctx context.Context, token string, itemID int64) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin reservation transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const wishlistQuery = `
		SELECT id
		FROM wishlists
		WHERE public_token = $1`

	var wishlistID int64
	if err := tx.QueryRow(ctx, wishlistQuery, token).Scan(&wishlistID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return publicwishlist.ErrWishlistNotFound
		}

		return fmt.Errorf("find wishlist by token: %w", err)
	}

	const lockItemQuery = `
		SELECT is_reserved
		FROM wishlist_items
		WHERE id = $1 AND wishlist_id = $2
		FOR UPDATE`

	var isReserved bool
	if err := tx.QueryRow(ctx, lockItemQuery, itemID, wishlistID).Scan(&isReserved); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return publicwishlist.ErrItemNotFound
		}

		return fmt.Errorf("lock wishlist item: %w", err)
	}

	if isReserved {
		return publicwishlist.ErrAlreadyReserved
	}

	const updateQuery = `
		UPDATE wishlist_items
		SET is_reserved = TRUE, reserved_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND wishlist_id = $2`

	if _, err := tx.Exec(ctx, updateQuery, itemID, wishlistID); err != nil {
		return fmt.Errorf("reserve wishlist item: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit reservation transaction: %w", err)
	}

	return nil
}

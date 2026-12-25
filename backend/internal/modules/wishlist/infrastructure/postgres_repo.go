package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/datebite/backend/internal/modules/wishlist/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) findActiveRoomID(ctx context.Context, userID string) (*string, error) {
	var roomID string
	err := r.pool.QueryRow(ctx, `
		SELECT pr.id
		FROM partner_rooms pr
		JOIN partner_members pm ON pm.room_id = pr.id
		WHERE pm.user_id = $1 AND pm.left_at IS NULL AND pr.status = 'active'
		LIMIT 1
	`, userID).Scan(&roomID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &roomID, nil
}

func (r *PostgresRepository) List(ctx context.Context, userID, scope string) ([]domain.WishlistItem, error) {
	roomID, err := r.findActiveRoomID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find active room for wishlist: %w", err)
	}

	query := `
		SELECT w.id, w.user_id, u.full_name, w.room_id, w.restaurant_id,
		       r.name, r.address, r.price_range_label, r.rating,
		       COALESCE(r.google_maps_url, ''), w.notes, w.created_at
		FROM wishlists w
		JOIN users u ON u.id = w.user_id
		JOIN restaurants r ON r.id = w.restaurant_id
		WHERE (
			($2 = 'personal' AND w.user_id = $1 AND w.room_id IS NULL)
			OR ($2 = 'shared' AND $3::uuid IS NOT NULL AND w.room_id = $3)
			OR ($2 = 'all' AND ((w.user_id = $1 AND w.room_id IS NULL) OR ($3::uuid IS NOT NULL AND w.room_id = $3)))
		)
		ORDER BY w.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID, scope, roomID)
	if err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	defer rows.Close()

	items := make([]domain.WishlistItem, 0)
	for rows.Next() {
		var it domain.WishlistItem
		if err := rows.Scan(
			&it.ID, &it.UserID, &it.AddedByName, &it.RoomID, &it.RestaurantID,
			&it.RestaurantName, &it.Address, &it.PriceRangeLabel, &it.Rating,
			&it.GoogleMapsURL, &it.Notes, &it.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan wishlist: %w", err)
		}
		it.IsShared = it.RoomID != nil
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) Add(ctx context.Context, input domain.AddWishlistInput) (*domain.WishlistItem, error) {
	var roomID *string
	if input.Shared {
		rid, err := r.findActiveRoomID(ctx, input.UserID)
		if err != nil {
			return nil, err
		}
		if rid == nil {
			return nil, sharederr.ErrNotFound
		}
		roomID = rid
	}

	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT id FROM wishlists
		WHERE restaurant_id = $1
		  AND (($2::uuid IS NULL AND user_id = $3 AND room_id IS NULL) OR ($2::uuid IS NOT NULL AND room_id = $2))
		LIMIT 1
	`, input.RestaurantID, roomID, input.UserID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(ctx, `
			INSERT INTO wishlists (user_id, room_id, restaurant_id, notes)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, input.UserID, roomID, input.RestaurantID, input.Notes).Scan(&id)
	}
	if err != nil {
		return nil, fmt.Errorf("upsert wishlist: %w", err)
	}

	var it domain.WishlistItem
	err = r.pool.QueryRow(ctx, `
		SELECT w.id, w.user_id, u.full_name, w.room_id, w.restaurant_id,
		       r.name, r.address, r.price_range_label, r.rating,
		       COALESCE(r.google_maps_url, ''), w.notes, w.created_at
		FROM wishlists w
		JOIN users u ON u.id = w.user_id
		JOIN restaurants r ON r.id = w.restaurant_id
		WHERE w.id = $1
	`, id).Scan(
		&it.ID, &it.UserID, &it.AddedByName, &it.RoomID, &it.RestaurantID,
		&it.RestaurantName, &it.Address, &it.PriceRangeLabel, &it.Rating,
		&it.GoogleMapsURL, &it.Notes, &it.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch created wishlist: %w", err)
	}
	it.IsShared = it.RoomID != nil
	return &it, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, wishlistID, userID string) error {
	roomID, err := r.findActiveRoomID(ctx, userID)
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, `
		DELETE FROM wishlists
		WHERE id = $1
		  AND (user_id = $2 OR ($3::uuid IS NOT NULL AND room_id = $3))
	`, wishlistID, userID, roomID)
	if err != nil {
		return fmt.Errorf("delete wishlist: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return sharederr.ErrForbidden
	}
	return nil
}

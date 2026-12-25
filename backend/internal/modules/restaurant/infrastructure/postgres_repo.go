package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/datebite/backend/internal/modules/restaurant/domain"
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

func (r *PostgresRepository) SearchLocal(ctx context.Context, query domain.SearchQuery) ([]domain.Restaurant, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, address, latitude, longitude, budget_tier, price_range_label,
		       rating, COALESCE(google_maps_url, ''), food_tags
		FROM restaurants
		WHERE ($1::smallint IS NULL OR budget_tier <= $1)
		  AND (
		      $2 = ''
		      OR name ILIKE '%' || $2 || '%'
		      OR EXISTS (
		          SELECT 1 FROM unnest(food_tags) AS tag
		          WHERE tag ILIKE '%' || $2 || '%' OR $2 ILIKE '%' || tag || '%'
		      )
		  )
		ORDER BY rating DESC NULLS LAST, name ASC
		LIMIT 30
	`, query.BudgetTier, query.Food)
	if err != nil {
		return nil, fmt.Errorf("search local restaurants: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Restaurant, 0)
	for rows.Next() {
		var rest domain.Restaurant
		if err := rows.Scan(
			&rest.ID, &rest.Name, &rest.Address, &rest.Latitude, &rest.Longitude,
			&rest.BudgetTier, &rest.PriceRangeLabel, &rest.Rating, &rest.GoogleMapsURL, &rest.FoodTags,
		); err != nil {
			return nil, fmt.Errorf("scan restaurant: %w", err)
		}
		if rest.GoogleMapsURL == "" {
			rest.GoogleMapsURL = fmt.Sprintf("https://www.google.com/maps/dir/?api=1&destination=%.6f,%.6f", rest.Latitude, rest.Longitude)
		}
		list = append(list, rest)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (*domain.Restaurant, error) {
	var rest domain.Restaurant
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, address, latitude, longitude, budget_tier, price_range_label,
		       rating, COALESCE(google_maps_url, ''), food_tags
		FROM restaurants
		WHERE id = $1
	`, id).Scan(
		&rest.ID, &rest.Name, &rest.Address, &rest.Latitude, &rest.Longitude,
		&rest.BudgetTier, &rest.PriceRangeLabel, &rest.Rating, &rest.GoogleMapsURL, &rest.FoodTags,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharederr.ErrNotFound
		}
		return nil, fmt.Errorf("find restaurant by id: %w", err)
	}
	if rest.GoogleMapsURL == "" {
		rest.GoogleMapsURL = fmt.Sprintf("https://www.google.com/maps/dir/?api=1&destination=%.6f,%.6f", rest.Latitude, rest.Longitude)
	}
	return &rest, nil
}

// UpsertExternal caches live external restaurants into PostgreSQL and attaches real UUID IDs
// so Wishlist and History foreign keys work seamlessly.
func (r *PostgresRepository) UpsertExternal(ctx context.Context, items []domain.Restaurant) ([]domain.Restaurant, error) {
	if len(items) == 0 {
		return items, nil
	}

	persisted := make([]domain.Restaurant, 0, len(items))
	for _, it := range items {
		provider := it.ExternalProvider
		if provider == "" {
			provider = "external"
		}
		extID := it.ExternalID
		if extID == "" {
			extID = fmt.Sprintf("%.5f,%.5f:%s", it.Latitude, it.Longitude, it.Name)
		}
		tags := it.FoodTags
		if tags == nil {
			tags = []string{}
		}

		var id string
		err := r.pool.QueryRow(ctx, `
			INSERT INTO restaurants (
				external_provider, external_id, name, address, latitude, longitude,
				budget_tier, price_range_label, rating, google_maps_url, food_tags, cached_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
			ON CONFLICT (external_provider, external_id)
			DO UPDATE SET
				name = EXCLUDED.name,
				address = EXCLUDED.address,
				latitude = EXCLUDED.latitude,
				longitude = EXCLUDED.longitude,
				budget_tier = EXCLUDED.budget_tier,
				price_range_label = COALESCE(EXCLUDED.price_range_label, restaurants.price_range_label),
				rating = COALESCE(EXCLUDED.rating, restaurants.rating),
				google_maps_url = EXCLUDED.google_maps_url,
				food_tags = EXCLUDED.food_tags,
				cached_at = NOW()
			RETURNING id
		`, provider, extID, it.Name, it.Address, it.Latitude, it.Longitude,
			it.BudgetTier, it.PriceRangeLabel, it.Rating, it.GoogleMapsURL, tags).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("upsert external restaurant %s: %w", it.Name, err)
		}
		it.ID = id
		persisted = append(persisted, it)
	}
	return persisted, nil
}

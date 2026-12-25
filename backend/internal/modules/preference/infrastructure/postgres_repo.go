package infrastructure

import (
	"context"
	"fmt"

	"github.com/datebite/backend/internal/modules/preference/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListCategoriesAndFoods(ctx context.Context) ([]domain.FoodCategory, []domain.Food, error) {
	catRows, err := r.pool.Query(ctx, `
		SELECT id, slug, name, icon
		FROM food_categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, nil, fmt.Errorf("query food categories: %w", err)
	}
	defer catRows.Close()

	categories := make([]domain.FoodCategory, 0)
	for catRows.Next() {
		var c domain.FoodCategory
		if err := catRows.Scan(&c.ID, &c.Slug, &c.Name, &c.Icon); err != nil {
			return nil, nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}
	if err := catRows.Err(); err != nil {
		return nil, nil, err
	}

	foodRows, err := r.pool.Query(ctx, `
		SELECT f.id, f.category_id, c.name, f.slug, f.name, f.description,
		       f.spice_level, f.budget_tier, f.estimated_min_price, f.estimated_max_price
		FROM foods f
		JOIN food_categories c ON c.id = f.category_id
		WHERE f.is_active = TRUE
		ORDER BY c.name ASC, f.name ASC
	`)
	if err != nil {
		return nil, nil, fmt.Errorf("query foods: %w", err)
	}
	defer foodRows.Close()

	foods := make([]domain.Food, 0)
	for foodRows.Next() {
		var f domain.Food
		if err := foodRows.Scan(
			&f.ID, &f.CategoryID, &f.CategoryName, &f.Slug, &f.Name, &f.Description,
			&f.SpiceLevel, &f.BudgetTier, &f.EstimatedMinPrice, &f.EstimatedMaxPrice,
		); err != nil {
			return nil, nil, fmt.Errorf("scan food: %w", err)
		}
		foods = append(foods, f)
	}
	return categories, foods, foodRows.Err()
}

func (r *PostgresRepository) GetUserPreferences(ctx context.Context, userID string) (*domain.UserPreferences, error) {
	var spice int
	if err := r.pool.QueryRow(ctx, `SELECT spice_tolerance FROM users WHERE id = $1`, userID).Scan(&spice); err != nil {
		return nil, fmt.Errorf("query user spice tolerance: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT food_id, preference
		FROM user_food_preferences
		WHERE user_id = $1
		ORDER BY updated_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query user preferences: %w", err)
	}
	defer rows.Close()

	items := make([]domain.UserFoodPreference, 0)
	for rows.Next() {
		var item domain.UserFoodPreference
		if err := rows.Scan(&item.FoodID, &item.Preference); err != nil {
			return nil, fmt.Errorf("scan preference: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &domain.UserPreferences{
		SpiceTolerance: spice,
		Items:          items,
	}, nil
}

func (r *PostgresRepository) SaveUserPreferences(ctx context.Context, userID string, spiceTolerance *int, items []domain.UserFoodPreference) (*domain.UserPreferences, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if spiceTolerance != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE users SET spice_tolerance = $2, updated_at = NOW() WHERE id = $1
		`, userID, *spiceTolerance); err != nil {
			return nil, fmt.Errorf("update spice tolerance: %w", err)
		}
	}

	for _, item := range items {
		if item.Preference == domain.PreferenceNeutral {
			if _, err := tx.Exec(ctx, `
				DELETE FROM user_food_preferences WHERE user_id = $1 AND food_id = $2
			`, userID, item.FoodID); err != nil {
				return nil, fmt.Errorf("delete neutral preference: %w", err)
			}
			continue
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO user_food_preferences (user_id, food_id, preference, updated_at)
			VALUES ($1, $2, $3, NOW())
			ON CONFLICT (user_id, food_id)
			DO UPDATE SET preference = EXCLUDED.preference, updated_at = NOW()
		`, userID, item.FoodID, item.Preference); err != nil {
			return nil, fmt.Errorf("upsert food preference: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit preferences: %w", err)
	}

	return r.GetUserPreferences(ctx, userID)
}

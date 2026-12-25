package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/datebite/backend/internal/modules/history/domain"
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

func (r *PostgresRepository) findActiveRoomID(ctx context.Context, userID string) (string, error) {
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
			return "", sharederr.ErrNotFound
		}
		return "", fmt.Errorf("find active room for history: %w", err)
	}
	return roomID, nil
}

func (r *PostgresRepository) GetOverviewForUser(ctx context.Context, userID string) (*domain.HistoryOverview, error) {
	roomID, err := r.findActiveRoomID(ctx, userID)
	if err != nil {
		if errors.Is(err, sharederr.ErrNotFound) {
			return &domain.HistoryOverview{
				Visits:        []domain.VisitHistory{},
				Sessions:      []domain.SessionHistory{},
				TopCategories: []domain.CategoryStat{},
			}, nil
		}
		return nil, err
	}

	visitRows, err := r.pool.Query(ctx, `
		SELECT eh.id, eh.room_id, eh.restaurant_id, r.name, r.address,
		       eh.food_id, f.name, eh.notes, eh.visited_at
		FROM eating_histories eh
		LEFT JOIN restaurants r ON r.id = eh.restaurant_id
		LEFT JOIN foods f ON f.id = eh.food_id
		WHERE eh.room_id = $1
		ORDER BY eh.visited_at DESC
		LIMIT 30
	`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query visits: %w", err)
	}
	defer visitRows.Close()

	visits := make([]domain.VisitHistory, 0)
	for visitRows.Next() {
		var v domain.VisitHistory
		if err := visitRows.Scan(
			&v.ID, &v.RoomID, &v.RestaurantID, &v.RestaurantName, &v.Address,
			&v.FoodID, &v.FoodName, &v.Notes, &v.VisitedAt,
		); err != nil {
			return nil, fmt.Errorf("scan visit: %w", err)
		}
		visits = append(visits, v)
	}
	if err := visitRows.Err(); err != nil {
		return nil, err
	}

	sessionRows, err := r.pool.Query(ctx, `
		SELECT ms.id, ms.mode, ms.status, f.name, c.name, ms.created_at
		FROM matching_sessions ms
		LEFT JOIN foods f ON f.id = ms.selected_food_id
		LEFT JOIN food_categories c ON c.id = f.category_id
		WHERE ms.room_id = $1
		ORDER BY ms.created_at DESC
		LIMIT 20
	`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query session history: %w", err)
	}
	defer sessionRows.Close()

	sessions := make([]domain.SessionHistory, 0)
	for sessionRows.Next() {
		var s domain.SessionHistory
		if err := sessionRows.Scan(&s.ID, &s.Mode, &s.Status, &s.SelectedFoodName, &s.CategoryName, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan session history: %w", err)
		}
		sessions = append(sessions, s)
	}
	if err := sessionRows.Err(); err != nil {
		return nil, err
	}

	statRows, err := r.pool.Query(ctx, `
		SELECT c.name, COUNT(*) AS total
		FROM matching_sessions ms
		JOIN foods f ON f.id = ms.selected_food_id
		JOIN food_categories c ON c.id = f.category_id
		WHERE ms.room_id = $1
		GROUP BY c.name
		ORDER BY total DESC, c.name ASC
		LIMIT 5
	`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query top categories: %w", err)
	}
	defer statRows.Close()

	stats := make([]domain.CategoryStat, 0)
	for statRows.Next() {
		var st domain.CategoryStat
		if err := statRows.Scan(&st.CategoryName, &st.Count); err != nil {
			return nil, fmt.Errorf("scan category stat: %w", err)
		}
		stats = append(stats, st)
	}

	return &domain.HistoryOverview{
		Visits:        visits,
		Sessions:      sessions,
		TopCategories: stats,
	}, statRows.Err()
}

func (r *PostgresRepository) RecordVisit(ctx context.Context, input domain.RecordVisitInput) (*domain.VisitHistory, error) {
	roomID, err := r.findActiveRoomID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	var id string
	err = r.pool.QueryRow(ctx, `
		INSERT INTO eating_histories (room_id, session_id, food_id, restaurant_id, notes)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, roomID, input.SessionID, input.FoodID, input.RestaurantID, input.Notes).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert eating history: %w", err)
	}

	var v domain.VisitHistory
	err = r.pool.QueryRow(ctx, `
		SELECT eh.id, eh.room_id, eh.restaurant_id, r.name, r.address,
		       eh.food_id, f.name, eh.notes, eh.visited_at
		FROM eating_histories eh
		LEFT JOIN restaurants r ON r.id = eh.restaurant_id
		LEFT JOIN foods f ON f.id = eh.food_id
		WHERE eh.id = $1
	`, id).Scan(
		&v.ID, &v.RoomID, &v.RestaurantID, &v.RestaurantName, &v.Address,
		&v.FoodID, &v.FoodName, &v.Notes, &v.VisitedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetch recorded visit: %w", err)
	}
	return &v, nil
}

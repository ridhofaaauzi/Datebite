package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/datebite/backend/internal/modules/matching/domain"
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

func (r *PostgresRepository) LoadActiveRoomContext(ctx context.Context, userID string) (*domain.RoomMatchingContext, error) {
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
			return nil, sharederr.ErrNotFound
		}
		return nil, fmt.Errorf("find active room for matching: %w", err)
	}

	// Load active room members and their spice tolerance
	memberRows, err := r.pool.Query(ctx, `
		SELECT u.id, u.full_name, u.spice_tolerance
		FROM partner_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.room_id = $1 AND pm.left_at IS NULL
		ORDER BY pm.joined_at ASC
	`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query room members: %w", err)
	}
	defer memberRows.Close()

	memberIndex := make(map[string]int)
	members := make([]domain.MemberPreferenceSnapshot, 0, 2)
	memberIDs := make([]string, 0, 2)
	for memberRows.Next() {
		var m domain.MemberPreferenceSnapshot
		if err := memberRows.Scan(&m.UserID, &m.FullName, &m.SpiceTolerance); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		m.Likes = make(map[string]bool)
		m.Dislikes = make(map[string]bool)
		memberIndex[m.UserID] = len(members)
		members = append(members, m)
		memberIDs = append(memberIDs, m.UserID)
	}
	if err := memberRows.Err(); err != nil {
		return nil, err
	}

	// Load food preferences for all active members in the room
	if len(memberIDs) > 0 {
		prefRows, err := r.pool.Query(ctx, `
			SELECT user_id, food_id, preference
			FROM user_food_preferences
			WHERE user_id::text = ANY($1::text[])
		`, memberIDs)
		if err != nil {
			return nil, fmt.Errorf("query member preferences: %w", err)
		}
		defer prefRows.Close()

		for prefRows.Next() {
			var uid, fid, pref string
			if err := prefRows.Scan(&uid, &fid, &pref); err != nil {
				return nil, fmt.Errorf("scan preference: %w", err)
			}
			idx, ok := memberIndex[uid]
			if !ok {
				continue
			}
			switch pref {
			case "like":
				members[idx].Likes[fid] = true
			case "dislike":
				members[idx].Dislikes[fid] = true
			}
		}
		if err := prefRows.Err(); err != nil {
			return nil, err
		}
	}

	// Load all active foods
	foodRows, err := r.pool.Query(ctx, `
		SELECT f.id, f.category_id, c.name, f.slug, f.name, f.description,
		       f.spice_level, f.budget_tier, f.estimated_min_price, f.estimated_max_price
		FROM foods f
		JOIN food_categories c ON c.id = f.category_id
		WHERE f.is_active = TRUE
		ORDER BY f.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query foods for matching: %w", err)
	}
	defer foodRows.Close()

	foods := make([]domain.FoodCandidate, 0)
	for foodRows.Next() {
		var f domain.FoodCandidate
		if err := foodRows.Scan(
			&f.ID, &f.CategoryID, &f.CategoryName, &f.Slug, &f.Name, &f.Description,
			&f.SpiceLevel, &f.BudgetTier, &f.EstimatedMinPrice, &f.EstimatedMaxPrice,
		); err != nil {
			return nil, fmt.Errorf("scan food candidate: %w", err)
		}
		foods = append(foods, f)
	}
	if err := foodRows.Err(); err != nil {
		return nil, err
	}

	return &domain.RoomMatchingContext{
		RoomID:  roomID,
		Members: members,
		Foods:   foods,
	}, nil
}

func (r *PostgresRepository) CreateSessionWithResults(ctx context.Context, session *domain.MatchingSession) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO matching_sessions (room_id, initiated_by, mode, budget_tier, category_id, status, selected_food_id, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CASE WHEN $8 THEN NOW() ELSE NULL END)
		RETURNING id, created_at
	`, session.RoomID, session.InitiatedBy, session.Mode, session.BudgetTier, session.CategoryID, session.Status, session.SelectedFoodID, session.Status == "completed").
		Scan(&session.ID, &session.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert matching session: %w", err)
	}

	for _, res := range session.Results {
		_, err := tx.Exec(ctx, `
			INSERT INTO matching_results (session_id, food_id, score, rank, is_fallback, is_selected)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, session.ID, res.FoodID, res.Score, res.Rank, res.IsFallback, res.IsSelected)
		if err != nil {
			return fmt.Errorf("insert matching result: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) GetSessionForMember(ctx context.Context, sessionID, userID string) (*domain.MatchingSession, error) {
	var s domain.MatchingSession
	var isMember bool
	err := r.pool.QueryRow(ctx, `
		SELECT ms.id, ms.room_id, ms.initiated_by, ms.mode, ms.budget_tier, ms.category_id,
		       ms.status, ms.selected_food_id, ms.created_at,
		       EXISTS(
		           SELECT 1 FROM partner_members pm
		           WHERE pm.room_id = ms.room_id AND pm.user_id = $2 AND pm.left_at IS NULL
		       ) AS is_member
		FROM matching_sessions ms
		WHERE ms.id = $1
	`, sessionID, userID).Scan(
		&s.ID, &s.RoomID, &s.InitiatedBy, &s.Mode, &s.BudgetTier, &s.CategoryID,
		&s.Status, &s.SelectedFoodID, &s.CreatedAt, &isMember,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharederr.ErrNotFound
		}
		return nil, fmt.Errorf("query matching session: %w", err)
	}
	if !isMember {
		return nil, sharederr.ErrForbidden
	}

	rows, err := r.pool.Query(ctx, `
		SELECT mr.food_id, f.name, c.name, f.description, f.spice_level, f.budget_tier,
		       f.estimated_min_price, f.estimated_max_price, mr.score, mr.rank, mr.is_fallback, mr.is_selected
		FROM matching_results mr
		JOIN foods f ON f.id = mr.food_id
		JOIN food_categories c ON c.id = f.category_id
		WHERE mr.session_id = $1
		ORDER BY mr.rank ASC
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("query matching results: %w", err)
	}
	defer rows.Close()

	s.Results = make([]domain.MatchingResultItem, 0)
	for rows.Next() {
		var item domain.MatchingResultItem
		if err := rows.Scan(
			&item.FoodID, &item.FoodName, &item.CategoryName, &item.Description,
			&item.SpiceLevel, &item.BudgetTier, &item.EstimatedMinPrice, &item.EstimatedMaxPrice,
			&item.Score, &item.Rank, &item.IsFallback, &item.IsSelected,
		); err != nil {
			return nil, fmt.Errorf("scan matching result: %w", err)
		}
		item.MatchedBoth = !item.IsFallback && item.Score >= 100
		s.Results = append(s.Results, item)
	}
	return &s, rows.Err()
}

func (r *PostgresRepository) SelectFoodForMember(ctx context.Context, sessionID, foodID, userID string) (*domain.MatchingSession, error) {
	session, err := r.GetSessionForMember(ctx, sessionID, userID)
	if err != nil {
		return nil, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		UPDATE matching_results SET is_selected = (food_id = $2) WHERE session_id = $1
	`, session.ID, foodID); err != nil {
		return nil, fmt.Errorf("update selected result: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE matching_sessions
		SET selected_food_id = $2, status = 'completed', completed_at = NOW()
		WHERE id = $1
	`, session.ID, foodID); err != nil {
		return nil, fmt.Errorf("update matching session selected food: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit select food: %w", err)
	}

	return r.GetSessionForMember(ctx, sessionID, userID)
}

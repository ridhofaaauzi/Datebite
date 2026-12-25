package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/datebite/backend/internal/modules/partner/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateRoomWithOwner(ctx context.Context, name, inviteCode, ownerUserID string) (*domain.PartnerRoom, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Ensure user is not already in an active room
	var existingRoomID string
	err = tx.QueryRow(ctx, `
		SELECT pm.room_id
		FROM partner_members pm
		JOIN partner_rooms pr ON pr.id = pm.room_id
		WHERE pm.user_id = $1 AND pm.left_at IS NULL AND pr.status = 'active'
		LIMIT 1
	`, ownerUserID).Scan(&existingRoomID)
	if err == nil {
		return nil, sharederr.ErrConflict
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("check existing room: %w", err)
	}

	var room domain.PartnerRoom
	err = tx.QueryRow(ctx, `
		INSERT INTO partner_rooms (name, invite_code, created_by, status, max_members)
		VALUES ($1, $2, $3, 'active', $4)
		RETURNING id, name, invite_code, created_by, status, max_members, created_at
	`, name, inviteCode, ownerUserID, domain.MaxMembersPerRoom).Scan(
		&room.ID, &room.Name, &room.InviteCode, &room.CreatedBy, &room.Status, &room.MaxMembers, &room.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, sharederr.ErrConflict
		}
		return nil, fmt.Errorf("insert partner room: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO partner_members (room_id, user_id, role)
		VALUES ($1, $2, 'owner')
	`, room.ID, ownerUserID)
	if err != nil {
		return nil, fmt.Errorf("insert owner member: %w", err)
	}

	members, err := fetchActiveMembers(ctx, tx, room.ID)
	if err != nil {
		return nil, err
	}
	room.Members = members

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create room: %w", err)
	}
	return &room, nil
}

func (r *PostgresRepository) JoinRoomByInviteCode(ctx context.Context, inviteCode, userID string) (*domain.PartnerRoom, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock target room row to prevent race conditions on the 2-member MVP limit (BR-01, BR-10)
	var room domain.PartnerRoom
	err = tx.QueryRow(ctx, `
		SELECT id, name, invite_code, created_by, status, max_members, created_at
		FROM partner_rooms
		WHERE invite_code = $1 AND status = 'active'
		FOR UPDATE
	`, inviteCode).Scan(
		&room.ID, &room.Name, &room.InviteCode, &room.CreatedBy, &room.Status, &room.MaxMembers, &room.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharederr.ErrNotFound
		}
		return nil, fmt.Errorf("lock room by invite code: %w", err)
	}

	// Check if user is already in another active room
	var currentRoomID string
	err = tx.QueryRow(ctx, `
		SELECT pm.room_id
		FROM partner_members pm
		JOIN partner_rooms pr ON pr.id = pm.room_id
		WHERE pm.user_id = $1 AND pm.left_at IS NULL AND pr.status = 'active'
		LIMIT 1
	`, userID).Scan(&currentRoomID)
	if err == nil {
		if currentRoomID == room.ID {
			members, mErr := fetchActiveMembers(ctx, tx, room.ID)
			if mErr != nil {
				return nil, mErr
			}
			room.Members = members
			if cErr := tx.Commit(ctx); cErr != nil {
				return nil, cErr
			}
			return &room, nil
		}
		return nil, sharederr.ErrConflict
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("check user active room: %w", err)
	}

	var activeCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM partner_members
		WHERE room_id = $1 AND left_at IS NULL
	`, room.ID).Scan(&activeCount); err != nil {
		return nil, fmt.Errorf("count active members: %w", err)
	}
	if activeCount >= room.MaxMembers {
		return nil, sharederr.ErrRoomFull
	}

	// Upsert membership in case user previously left and rejoins
	_, err = tx.Exec(ctx, `
		INSERT INTO partner_members (room_id, user_id, role, joined_at, left_at)
		VALUES ($1, $2, 'member', NOW(), NULL)
		ON CONFLICT (room_id, user_id)
		DO UPDATE SET left_at = NULL, joined_at = NOW()
	`, room.ID, userID)
	if err != nil {
		return nil, fmt.Errorf("insert partner member: %w", err)
	}

	members, err := fetchActiveMembers(ctx, tx, room.ID)
	if err != nil {
		return nil, err
	}
	room.Members = members

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit join room: %w", err)
	}
	return &room, nil
}

func (r *PostgresRepository) FindActiveRoomByUserID(ctx context.Context, userID string) (*domain.PartnerRoom, error) {
	var room domain.PartnerRoom
	err := r.pool.QueryRow(ctx, `
		SELECT pr.id, pr.name, pr.invite_code, pr.created_by, pr.status, pr.max_members, pr.created_at
		FROM partner_rooms pr
		JOIN partner_members pm ON pm.room_id = pr.id
		WHERE pm.user_id = $1 AND pm.left_at IS NULL AND pr.status = 'active'
		LIMIT 1
	`, userID).Scan(
		&room.ID, &room.Name, &room.InviteCode, &room.CreatedBy, &room.Status, &room.MaxMembers, &room.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharederr.ErrNotFound
		}
		return nil, fmt.Errorf("find active room: %w", err)
	}

	members, err := fetchActiveMembers(ctx, r.pool, room.ID)
	if err != nil {
		return nil, err
	}
	room.Members = members
	return &room, nil
}

func (r *PostgresRepository) LeaveRoom(ctx context.Context, roomID, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE partner_members
		SET left_at = NOW()
		WHERE room_id = $1 AND user_id = $2 AND left_at IS NULL
	`, roomID, userID)
	if err != nil {
		return fmt.Errorf("leave room: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return sharederr.ErrForbidden
	}

	var remaining int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM partner_members WHERE room_id = $1 AND left_at IS NULL
	`, roomID).Scan(&remaining); err != nil {
		return fmt.Errorf("count remaining members: %w", err)
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE partner_rooms SET status = 'archived', updated_at = NOW() WHERE id = $1
		`, roomID); err != nil {
			return fmt.Errorf("archive empty room: %w", err)
		}
	}

	return tx.Commit(ctx)
}

type queryable interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func fetchActiveMembers(ctx context.Context, q queryable, roomID string) ([]domain.Member, error) {
	rows, err := q.Query(ctx, `
		SELECT pm.user_id, u.full_name, pm.role, pm.joined_at
		FROM partner_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.room_id = $1 AND pm.left_at IS NULL
		ORDER BY pm.joined_at ASC
	`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query active members: %w", err)
	}
	defer rows.Close()

	members := make([]domain.Member, 0, domain.MaxMembersPerRoom)
	for rows.Next() {
		var m domain.Member
		if err := rows.Scan(&m.UserID, &m.FullName, &m.Role, &m.JoinedAt); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

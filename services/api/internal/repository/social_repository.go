package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/pagination"
)

// SocialRepository handles comments, likes, groups, notifications, devices.
type SocialRepository struct {
	db *postgres.DB
}

func NewSocialRepository(db *postgres.DB) *SocialRepository {
	return &SocialRepository{db: db}
}

func (r *SocialRepository) CreateComment(ctx context.Context, targetType string, targetID, userID uuid.UUID, body string) (*domain.Comment, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var c domain.Comment
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO comments (target_type, target_id, user_id, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, target_type, target_id, user_id, body, created_at`,
		targetType, targetID, userID, body,
	).Scan(&c.ID, &c.TargetType, &c.TargetID, &c.UserID, &c.Body, &c.CreatedAt)
	return &c, err
}

func (r *SocialRepository) ListComments(ctx context.Context, targetType string, targetID uuid.UUID, limit int) ([]domain.Comment, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	limit = pagination.NormalizeLimit(limit)
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, target_type, target_id, user_id, body, created_at
		FROM comments WHERE target_type=$1 AND target_id=$2
		ORDER BY created_at DESC LIMIT $3`, targetType, targetID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(&c.ID, &c.TargetType, &c.TargetID, &c.UserID, &c.Body, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *SocialRepository) DeleteComment(ctx context.Context, id, userID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM comments WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("comment not found")
	}
	return nil
}

func (r *SocialRepository) Like(ctx context.Context, userID uuid.UUID, targetType string, targetID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO likes (user_id, target_type, target_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		userID, targetType, targetID)
	return err
}

func (r *SocialRepository) Unlike(ctx context.Context, userID uuid.UUID, targetType string, targetID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		DELETE FROM likes WHERE user_id=$1 AND target_type=$2 AND target_id=$3`,
		userID, targetType, targetID)
	return err
}

func (r *SocialRepository) CreateGroup(ctx context.Context, ownerID uuid.UUID, in domain.CreateGroupInput) (*domain.Group, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var g domain.Group
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO groups (name, description, owner_id) VALUES ($1, $2, $3)
		RETURNING id, name, description, owner_id, created_at, updated_at`,
		in.Name, in.Description, ownerID,
	).Scan(&g.ID, &g.Name, &g.Description, &g.OwnerID, &g.CreatedAt, &g.UpdatedAt)
	if err == nil {
		_, _ = r.db.Pool.Exec(ctx, `
			INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'owner')`, g.ID, ownerID)
	}
	return &g, err
}

func (r *SocialRepository) GetGroup(ctx context.Context, id uuid.UUID) (*domain.Group, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var g domain.Group
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, name, description, owner_id, created_at, updated_at FROM groups WHERE id=$1`, id,
	).Scan(&g.ID, &g.Name, &g.Description, &g.OwnerID, &g.CreatedAt, &g.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("group not found")
	}
	return &g, err
}

func (r *SocialRepository) UpdateGroup(ctx context.Context, id uuid.UUID, in domain.UpdateGroupInput) (*domain.Group, error) {
	g, err := r.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	name, desc := g.Name, g.Description
	if in.Name != nil {
		name = *in.Name
	}
	if in.Description != nil {
		desc = in.Description
	}
	err = r.db.Pool.QueryRow(ctx, `
		UPDATE groups SET name=$2, description=$3, updated_at=NOW() WHERE id=$1
		RETURNING id, name, description, owner_id, created_at, updated_at`,
		id, name, desc,
	).Scan(&g.ID, &g.Name, &g.Description, &g.OwnerID, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (r *SocialRepository) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM groups WHERE id=$1`, id)
	return err
}

func (r *SocialRepository) JoinGroup(ctx context.Context, groupID, userID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, 'member') ON CONFLICT DO NOTHING`,
		groupID, userID)
	return err
}

func (r *SocialRepository) ListNotifications(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Notification, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	limit = pagination.NormalizeLimit(limit)
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, user_id, type, payload, read_at, created_at
		FROM notifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Payload, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *SocialRepository) MarkNotificationRead(ctx context.Context, id, userID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE notifications SET read_at=NOW() WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("notification not found")
	}
	return nil
}

func (r *SocialRepository) RegisterDevice(ctx context.Context, userID uuid.UUID, in domain.RegisterDeviceInput) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO device_tokens (user_id, fcm_token, platform)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, fcm_token) DO UPDATE SET platform=EXCLUDED.platform, updated_at=NOW()`,
		userID, in.FCMToken, in.Platform)
	return err
}

func (r *SocialRepository) CreateNotification(ctx context.Context, userID uuid.UUID, notifType string, payload map[string]any) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	raw, _ := json.Marshal(payload)
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO notifications (user_id, type, payload) VALUES ($1, $2, $3)`,
		userID, notifType, raw)
	return err
}

func (r *SocialRepository) WriteAudit(ctx context.Context, adminID uuid.UUID, action, targetType string, targetID uuid.UUID, metadata map[string]any) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	raw, _ := json.Marshal(metadata)
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO admin_audit_log (admin_id, action, target_type, target_id, metadata)
		VALUES ($1, $2, $3, $4, $5)`, adminID, action, targetType, targetID, raw)
	return err
}

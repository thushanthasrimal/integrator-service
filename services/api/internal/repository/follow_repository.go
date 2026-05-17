package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
)

// FollowRepository manages follows.
type FollowRepository struct {
	db *postgres.DB
}

func NewFollowRepository(db *postgres.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

func (r *FollowRepository) Follow(ctx context.Context, followerID uuid.UUID, followableType string, followableID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO follows (follower_id, followable_type, followable_id)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		followerID, followableType, followableID)
	return err
}

func (r *FollowRepository) Unfollow(ctx context.Context, followerID uuid.UUID, followableType string, followableID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		DELETE FROM follows WHERE follower_id=$1 AND followable_type=$2 AND followable_id=$3`,
		followerID, followableType, followableID)
	return err
}

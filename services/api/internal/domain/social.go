package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	FollowableTypeUser    = "user"
	FollowableTypeVehicle = "vehicle"

	TargetTypeVehicle = "vehicle"
	TargetTypeListing = "listing"
	TargetTypeComment = "comment"
)

// Follow represents a follow relationship.
type Follow struct {
	FollowerID     uuid.UUID `json:"follower_id"`
	FollowableType string    `json:"followable_type"`
	FollowableID   uuid.UUID `json:"followable_id"`
	CreatedAt      time.Time `json:"created_at"`
}

// Comment on a vehicle or listing.
type Comment struct {
	ID         uuid.UUID `json:"id"`
	TargetType string    `json:"target_type"`
	TargetID   uuid.UUID `json:"target_id"`
	UserID     uuid.UUID `json:"user_id"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateCommentInput adds a comment.
type CreateCommentInput struct {
	Body string `json:"body"`
}

// Like represents a like.
type Like struct {
	UserID     uuid.UUID `json:"user_id"`
	TargetType string    `json:"target_type"`
	TargetID   uuid.UUID `json:"target_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// Group is a community group.
type Group struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	OwnerID     uuid.UUID `json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateGroupInput creates a group.
type CreateGroupInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// UpdateGroupInput updates a group.
type UpdateGroupInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// Notification is an in-app notification.
type Notification struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	ReadAt    *time.Time      `json:"read_at,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// RegisterDeviceInput registers FCM token.
type RegisterDeviceInput struct {
	FCMToken string `json:"fcm_token"`
	Platform string `json:"platform"`
}

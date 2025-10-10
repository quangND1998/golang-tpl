package repository

import (
	"context"
	"time"
)

// ActivityLog represents user/system activity
// This will be stored in MongoDB (flexible schema)
type ActivityLog struct {
	ID         string                 `bson:"_id,omitempty"`
	EntityType string                 `bson:"entity_type"` // product, user, order, etc.
	EntityID   string                 `bson:"entity_id"`
	Action     string                 `bson:"action"` // created, updated, deleted, etc.
	UserID     string                 `bson:"user_id,omitempty"`
	IPAddress  string                 `bson:"ip_address,omitempty"`
	UserAgent  string                 `bson:"user_agent,omitempty"`
	Metadata   map[string]interface{} `bson:"metadata,omitempty"` // Flexible data
	OccurredAt time.Time              `bson:"occurred_at"`
}

// ActivityRepository defines operations for activity logs
// This interface will be implemented by MongoDB store
type ActivityRepository interface {
	// Log activity
	Log(ctx context.Context, activity *ActivityLog) error

	// Query operations
	FindByEntity(ctx context.Context, entityType, entityID string, limit int) ([]*ActivityLog, error)
	FindByUser(ctx context.Context, userID string, limit int) ([]*ActivityLog, error)
	FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*ActivityLog, error)

	// Analytics
	CountByAction(ctx context.Context, action string, from, to time.Time) (int64, error)
	GetStatsByEntity(ctx context.Context, entityType string, from, to time.Time) (map[string]int64, error)
}

package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
)

// ActivityStore implements repository.ActivityRepository for MongoDB
type ActivityStore struct {
	db         *mongo.Database
	collection *mongo.Collection
}

// NewActivityStore creates a new MongoDB activity store
func NewActivityStore(db *mongo.Database) *ActivityStore {
	return &ActivityStore{
		db:         db,
		collection: db.Collection("activities"),
	}
}

// Log inserts a new activity log
func (s *ActivityStore) Log(ctx context.Context, activity *repository.ActivityLog) error {
	if activity.OccurredAt.IsZero() {
		activity.OccurredAt = time.Now()
	}

	_, err := s.collection.InsertOne(ctx, activity)
	if err != nil {
		return fmt.Errorf("failed to log activity: %w", err)
	}

	return nil
}

// FindByEntity retrieves activities for a specific entity
func (s *ActivityStore) FindByEntity(ctx context.Context, entityType, entityID string, limit int) ([]*repository.ActivityLog, error) {
	filter := bson.M{
		"entity_type": entityType,
		"entity_id":   entityID,
	}

	return s.find(ctx, filter, limit)
}

// FindByUser retrieves activities by user
func (s *ActivityStore) FindByUser(ctx context.Context, userID string, limit int) ([]*repository.ActivityLog, error) {
	filter := bson.M{"user_id": userID}
	return s.find(ctx, filter, limit)
}

// FindByDateRange retrieves activities within a date range
func (s *ActivityStore) FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*repository.ActivityLog, error) {
	filter := bson.M{
		"occurred_at": bson.M{
			"$gte": from,
			"$lte": to,
		},
	}

	return s.find(ctx, filter, limit)
}

// CountByAction counts activities by action type
func (s *ActivityStore) CountByAction(ctx context.Context, action string, from, to time.Time) (int64, error) {
	filter := bson.M{
		"action": action,
		"occurred_at": bson.M{
			"$gte": from,
			"$lte": to,
		},
	}

	count, err := s.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count activities: %w", err)
	}

	return count, nil
}

// GetStatsByEntity gets statistics grouped by entity type
func (s *ActivityStore) GetStatsByEntity(ctx context.Context, entityType string, from, to time.Time) (map[string]int64, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"entity_type": entityType,
			"occurred_at": bson.M{
				"$gte": from,
				"$lte": to,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$action",
			"count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := s.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate activities: %w", err)
	}
	defer cursor.Close(ctx)

	stats := make(map[string]int64)
	for cursor.Next(ctx) {
		var result struct {
			Action string `bson:"_id"`
			Count  int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode result: %w", err)
		}
		stats[result.Action] = result.Count
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return stats, nil
}

// find is a helper method to query activities
func (s *ActivityStore) find(ctx context.Context, filter bson.M, limit int) ([]*repository.ActivityLog, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "occurred_at", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := s.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find activities: %w", err)
	}
	defer cursor.Close(ctx)

	var activities []*repository.ActivityLog
	if err := cursor.All(ctx, &activities); err != nil {
		return nil, fmt.Errorf("failed to decode activities: %w", err)
	}

	return activities, nil
}

// createIndexes creates necessary indexes for performance (private method)
func (s *ActivityStore) createIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "entity_type", Value: 1},
				{Key: "entity_id", Value: 1},
				{Key: "occurred_at", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "occurred_at", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "action", Value: 1},
				{Key: "occurred_at", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "occurred_at", Value: -1}},
		},
	}

	_, err := s.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

package persistence

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"go.mongodb.org/mongo-driver/mongo"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// DatabaseManager quản lý database connections một cách đơn giản
type DatabaseManager struct {
	mysql  *sqlx.DB
	mongo  *mongo.Database
	logger *logger.Logger
	closed bool
	mu     sync.RWMutex
}

// NewDatabaseManager tạo database manager mới
func NewDatabaseManager(mysql *sqlx.DB, mongo *mongo.Database, logger *logger.Logger) *DatabaseManager {
	return &DatabaseManager{
		mysql:  mysql,
		mongo:  mongo,
		logger: logger,
	}
}

// Initialize khởi tạo databases và verify connections
func (dm *DatabaseManager) Initialize(ctx context.Context) error {
	dm.logger.Info("Database manager initialized")

	// Verify MySQL connection
	if dm.mysql != nil {
		if err := dm.mysql.PingContext(ctx); err != nil {
			return fmt.Errorf("MySQL connection verification failed: %w", err)
		}
		dm.logger.Info("MySQL connection verified")
	}

	// Verify MongoDB connection
	if dm.mongo != nil {
		if err := dm.mongo.Client().Ping(ctx, nil); err != nil {
			return fmt.Errorf("MongoDB connection verification failed: %w", err)
		}
		dm.logger.Info("MongoDB connection verified")
	}

	return nil
}

// IsClosed returns whether the database manager is closed
func (dm *DatabaseManager) IsClosed() bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.closed
}

// Close đóng tất cả database connections
func (dm *DatabaseManager) Close(ctx context.Context) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	// Protection against double close
	if dm.closed {
		dm.logger.Debug("Database manager already closed, skipping")
		return nil
	}

	dm.logger.Info("Closing database connections...")

	var lastErr error

	// Close MySQL connection
	if dm.mysql != nil {
		if err := dm.mysql.Close(); err != nil {
			dm.logger.Warn("Failed to close MySQL connection", "error", err)
			lastErr = err
		} else {
			dm.logger.Info("MySQL connection closed")
		}
		dm.mysql = nil // Prevent double close
	}

	// Close MongoDB connection
	if dm.mongo != nil {
		// Tạo context với timeout cho MongoDB disconnect
		disconnectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		if err := dm.mongo.Client().Disconnect(disconnectCtx); err != nil {
			dm.logger.Warn("Failed to close MongoDB connection", "error", err)
			lastErr = err
		} else {
			dm.logger.Info("MongoDB connection closed")
		}
		dm.mongo = nil // Prevent double close
	}

	dm.closed = true
	dm.logger.Info("Database connections closed")
	return lastErr
}

package connections

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// GRPCManager manages gRPC connections with connection pooling
type GRPCManager struct {
	target         string
	config         *config.Config
	logger         *logger.Logger
	connections    []*grpc.ClientConn
	maxConnections int
	initialSize    int
	keepAliveTime  time.Duration
	currentIndex   int
	mutex          sync.RWMutex
	initialized    bool
}

// NewGRPCManager creates a new gRPC connection manager
func NewGRPCManager(target string, cfg *config.Config, log *logger.Logger) *GRPCManager {
	return &GRPCManager{
		target:         target,
		config:         cfg,
		logger:         log,
		maxConnections: 50,
		initialSize:    10,
		keepAliveTime:  5 * time.Second,
	}
}

// Initialize sets up the connection pool
func (gm *GRPCManager) Initialize() error {
	gm.logger.Info("Initializing gRPC connection manager",
		"target", gm.target,
		"max_size", gm.maxConnections,
		"initial_size", gm.initialSize,
		"keep_alive_time", gm.keepAliveTime)

	// Create initial connections
	for i := 0; i < gm.initialSize; i++ {
		conn, err := gm.createConnection()
		if err != nil {
			// Clean up any created connections
			gm.cleanup()
			return fmt.Errorf("failed to create initial connection %d: %w", i, err)
		}
		gm.connections = append(gm.connections, conn)
	}

	gm.initialized = true
	gm.logger.Info("gRPC Connection Manager initialized",
		"target", gm.target,
		"max_size", gm.maxConnections,
		"initial_size", gm.initialSize,
		"keep_alive_time", gm.keepAliveTime)

	return nil
}

// GetConnection returns a connection from the pool
func (gm *GRPCManager) GetConnection() (*grpc.ClientConn, error) {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()

	if !gm.initialized {
		return nil, fmt.Errorf("connection manager not initialized")
	}

	// Use round-robin to select connection
	if len(gm.connections) == 0 {
		return nil, fmt.Errorf("no connections available")
	}

	conn := gm.connections[gm.currentIndex]
	gm.currentIndex = (gm.currentIndex + 1) % len(gm.connections)

	// Check if connection is healthy
	if gm.isConnectionHealthy(conn) {
		return conn, nil
	}

	// Create new connection if current one is unhealthy
	newConn, err := gm.createConnection()
	if err != nil {
		return nil, fmt.Errorf("failed to create new connection: %w", err)
	}

	// Replace unhealthy connection
	gm.connections[gm.currentIndex] = newConn
	return newConn, nil
}

// createConnection creates a new gRPC connection
func (gm *GRPCManager) createConnection() (*grpc.ClientConn, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:    gm.keepAliveTime,
			Timeout: gm.keepAliveTime,
		}),
	}

	conn, err := grpc.Dial(gm.target, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", gm.target, err)
	}

	gm.logger.Debug("Created new gRPC connection", "target", gm.target)
	return conn, nil
}

// isConnectionHealthy checks if a connection is healthy
func (gm *GRPCManager) isConnectionHealthy(conn *grpc.ClientConn) bool {
	state := conn.GetState()
	return state.String() == "READY"
}

// Shutdown gracefully shuts down all connections
func (gm *GRPCManager) Shutdown(ctx context.Context) error {
	gm.logger.Info("Shutting down gRPC connection manager")

	gm.mutex.Lock()
	defer gm.mutex.Unlock()

	// Close all connections
	for i, conn := range gm.connections {
		if err := conn.Close(); err != nil {
			gm.logger.Warn("Failed to close gRPC connection",
				"index", i,
				"error", err)
		}
	}

	gm.connections = nil
	gm.initialized = false

	gm.logger.Info("gRPC connection manager shutdown completed")
	return nil
}

// GetStats returns connection pool statistics
func (gm *GRPCManager) GetStats() map[string]interface{} {
	gm.mutex.RLock()
	defer gm.mutex.RUnlock()

	return map[string]interface{}{
		"target":          gm.target,
		"initialized":     gm.initialized,
		"current_size":    len(gm.connections),
		"max_connections": gm.maxConnections,
		"initial_size":    gm.initialSize,
		"keep_alive_time": gm.keepAliveTime.String(),
		"current_index":   gm.currentIndex,
	}
}

// cleanup closes all connections
func (gm *GRPCManager) cleanup() {
	for i, conn := range gm.connections {
		if err := conn.Close(); err != nil {
			gm.logger.Warn("Failed to close connection during cleanup",
				"index", i,
				"error", err)
		}
	}
	gm.connections = nil
}

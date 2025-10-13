package server

import (
	"context"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// LifecycleManager manages the server lifecycle
type LifecycleManager struct {
	config *config.Config
	logger *logger.Logger
	server *Server
}

// NewLifecycleManager creates a new lifecycle manager
func NewLifecycleManager(
	cfg *config.Config,
	logger *logger.Logger,
	server *Server,
) *LifecycleManager {
	return &LifecycleManager{
		config: cfg,
		logger: logger,
		server: server,
	}
}

// Start initializes the server lifecycle
func (lm *LifecycleManager) Start(ctx context.Context) error {
	lm.logger.Info("Starting server lifecycle...")

	// Start the server
	if err := lm.server.Start(); err != nil {
		lm.logger.Error("Failed to start server", "error", err)
		return err
	}

	lm.logger.Info("Server lifecycle started successfully")
	return nil
}

// Stop gracefully stops the server lifecycle
func (lm *LifecycleManager) Stop(ctx context.Context) error {
	lm.logger.Info("Stopping server lifecycle...")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, lm.server.GetShutdownTimeout())
	defer cancel()

	// Shutdown the server
	if err := lm.server.Shutdown(shutdownCtx); err != nil {
		lm.logger.Error("Failed to shutdown server", "error", err)
		return err
	}

	lm.logger.Info("Server lifecycle stopped successfully")
	return nil
}

// GetShutdownTimeout returns the configured shutdown timeout
func (lm *LifecycleManager) GetShutdownTimeout() time.Duration {
	return lm.server.GetShutdownTimeout()
}

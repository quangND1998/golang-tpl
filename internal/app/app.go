package app

import (
	"context"
	"fmt"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/persistence"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

type Application struct {
	cfg             *config.Config
	log             *logger.Logger
	server          *server.Server
	databaseManager *persistence.DatabaseManager
}

func (a *Application) Run(ctx context.Context) error {
	a.log.Info("Starting application", "name", a.cfg.Server.Name)

	// Initialize database manager
	a.log.Info("Initializing database manager...")
	if err := a.databaseManager.Initialize(ctx); err != nil {
		a.log.Error("Failed to initialize database manager", "error", err)
		return fmt.Errorf("database initialization failed: %w", err)
	}
	a.log.Info("Database manager initialized successfully")

	// Start server - FX will handle graceful shutdown
	return a.server.Start()
}

func (a *Application) Shutdown(ctx context.Context) error {
	a.log.Info("Shutting down application...")

	// Shutdown server first
	if err := a.server.Shutdown(ctx); err != nil {
		a.log.Error("Failed to shutdown server gracefully", "error", err)
		// Không return error ngay, tiếp tục cleanup
	}

	// Close database connections
	if err := a.databaseManager.Close(ctx); err != nil {
		a.log.Warn("Failed to close database connections", "error", err)
		// Không return error, chỉ log warning
	}

	a.log.Info("Application stopped gracefully")
	return nil
}

func (a *Application) ShutdownTimeout() time.Duration {
	return a.cfg.Server.ShutdownTimeout
}

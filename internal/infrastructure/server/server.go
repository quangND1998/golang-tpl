package server

import (
	"context"
	"fmt"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server/gateways"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server/middleware"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/interfaces/grpc"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// Server represents the main server orchestrator
type Server struct {
	config                *config.Config
	logger                *logger.Logger
	internalGRPCServer    *gateways.GRPCServer
	publicHTTPGateway     *gateways.PublicGateway
	privateHTTPGateway    *gateways.PrivateGateway
	productCommandHandler *grpc.ProductCommandHandler
	productQueryHandler   *grpc.ProductQueryHandler
	authHandler           *grpc.AuthHandler
	smartInterceptors     *middleware.SmartInterceptors
	metadataInjector      *middleware.MetadataInjectionInterceptor
}

func NewServer(
	cfg *config.Config,
	logger *logger.Logger,
	productCommandHandler *grpc.ProductCommandHandler,
	productQueryHandler *grpc.ProductQueryHandler,
	authHandler *grpc.AuthHandler,
	smartInterceptors *middleware.SmartInterceptors,
	metadataInjector *middleware.MetadataInjectionInterceptor,
) *Server {
	return &Server{
		config:                cfg,
		logger:                logger,
		productCommandHandler: productCommandHandler,
		productQueryHandler:   productQueryHandler,
		authHandler:           authHandler,
		smartInterceptors:     smartInterceptors,
		metadataInjector:      metadataInjector,
	}
}

func (s *Server) Start() error {
	s.logger.Info("Starting server with configuration",
		"public_port", s.config.Server.PublicPort,
		"private_port", s.config.Server.PrivatePort,
		"internal_port", s.config.Server.InternalPort,
		"http_enabled", s.config.Server.HTTPEnabled,
		"grpc_enabled", s.config.Server.GRPCEnabled)

	// Initialize internal gRPC server
	if s.config.Server.GRPCEnabled {
		s.internalGRPCServer = gateways.NewGRPCServer(s.config, s.logger, s.productCommandHandler, s.productQueryHandler, s.authHandler, s.smartInterceptors, s.metadataInjector)
		if err := s.internalGRPCServer.Start(); err != nil {
			return fmt.Errorf("failed to start internal gRPC server: %w", err)
		}
	}

	// Initialize HTTP gateways
	if s.config.Server.HTTPEnabled {
		s.publicHTTPGateway = gateways.NewPublicGateway(s.config, s.logger)
		if err := s.publicHTTPGateway.Start(); err != nil {
			return fmt.Errorf("failed to start public HTTP gateway: %w", err)
		}

		s.privateHTTPGateway = gateways.NewPrivateGateway(s.config, s.logger)
		if err := s.privateHTTPGateway.Start(); err != nil {
			return fmt.Errorf("failed to start private HTTP gateway: %w", err)
		}
	}

	s.logger.Info("All servers started successfully",
		"public_port", s.config.Server.PublicPort,
		"private_port", s.config.Server.PrivatePort,
		"internal_port", s.config.Server.InternalPort,
		"grpc_enabled", s.config.Server.GRPCEnabled,
		"http_enabled", s.config.Server.HTTPEnabled,
		"architecture", "three-port-smart-interceptors")

	return nil
}

// Shutdown gracefully shuts down all server components
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down all servers...")

	// Shutdown HTTP gateways
	if s.publicHTTPGateway != nil {
		if err := s.publicHTTPGateway.Shutdown(ctx); err != nil {
			s.logger.Error("Failed to shutdown public HTTP gateway", "error", err)
		}
	}

	if s.privateHTTPGateway != nil {
		if err := s.privateHTTPGateway.Shutdown(ctx); err != nil {
			s.logger.Error("Failed to shutdown private HTTP gateway", "error", err)
		}
	}

	// Shutdown internal gRPC server
	if s.internalGRPCServer != nil {
		if err := s.internalGRPCServer.Shutdown(ctx); err != nil {
			s.logger.Error("Failed to shutdown internal gRPC server", "error", err)
		}
	}

	s.logger.Info("All servers stopped gracefully")
	return nil
}

// GetShutdownTimeout returns the configured shutdown timeout
func (s *Server) GetShutdownTimeout() time.Duration {
	return s.config.Server.ShutdownTimeout
}

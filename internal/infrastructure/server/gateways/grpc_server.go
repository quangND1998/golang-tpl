package gateways

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server/middleware"
	grpchandlers "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/interfaces/grpc"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
	authv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/auth/v1"
	productv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/product/v1"
)

// GRPCServer handles internal gRPC requests
type GRPCServer struct {
	port                  int
	config                *config.Config
	logger                *logger.Logger
	grpcServer            *grpc.Server
	healthServer          *health.Server
	productCommandHandler *grpchandlers.ProductCommandHandler
	productQueryHandler   *grpchandlers.ProductQueryHandler
	authHandler           *grpchandlers.AuthHandler
	smartInterceptors     *middleware.SmartInterceptors
	metadataInjector      *middleware.MetadataInjectionInterceptor
}

func NewGRPCServer(
	cfg *config.Config,
	logger *logger.Logger,
	productCommandHandler *grpchandlers.ProductCommandHandler,
	productQueryHandler *grpchandlers.ProductQueryHandler,
	authHandler *grpchandlers.AuthHandler,
	smartInterceptors *middleware.SmartInterceptors,
	metadataInjector *middleware.MetadataInjectionInterceptor,
) *GRPCServer {
	return &GRPCServer{
		port:                  cfg.Server.InternalPort,
		config:                cfg,
		logger:                logger,
		productCommandHandler: productCommandHandler,
		productQueryHandler:   productQueryHandler,
		authHandler:           authHandler,
		smartInterceptors:     smartInterceptors,
		metadataInjector:      metadataInjector,
	}
}

func (s *GRPCServer) Start() error {
	s.logger.Info("Starting internal gRPC server", "port", s.port)

	// Create gRPC server with Smart Interceptors
	s.grpcServer = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			s.metadataInjector.UnaryInterceptor(),
			s.smartInterceptors.UnaryInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			s.metadataInjector.StreamInterceptor(),
			s.smartInterceptors.StreamInterceptor(),
		),
	)

	// Setup health server
	//todonamdam: nó hoạt động thế nào ? đã triển khai xong chưa ?
	if err := s.setupHealthServer(); err != nil {
		return fmt.Errorf("failed to setup health server: %w", err)
	}

	// Register services
	//todonamdam: chưa có register ?
	if err := s.registerServices(); err != nil {
		return fmt.Errorf("failed to register services: %w", err)
	}

	// Start server
	// todonamdam: startServer đã triển khai đúng chưa ?
	if err := s.startServer(); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	s.logger.Info("Internal gRPC server started successfully", "port", s.port)
	return nil
}

// Shutdown gracefully shuts down the gRPC server
func (s *GRPCServer) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down internal gRPC server")

	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}

	if s.healthServer != nil {
		s.healthServer.Shutdown()
	}

	s.logger.Info("Internal gRPC server shutdown completed")
	return nil
}

// setupHealthServer sets up the health check server
func (s *GRPCServer) setupHealthServer() error {
	s.healthServer = health.NewServer()
	grpc_health_v1.RegisterHealthServer(s.grpcServer, s.healthServer)

	// Set service status to serving
	s.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	s.healthServer.SetServingStatus("ProductCommandService", grpc_health_v1.HealthCheckResponse_SERVING)
	s.healthServer.SetServingStatus("ProductQueryService", grpc_health_v1.HealthCheckResponse_SERVING)
	s.healthServer.SetServingStatus("AuthService", grpc_health_v1.HealthCheckResponse_SERVING)

	s.logger.Info("gRPC health server configured")
	return nil
}

// registerServices registers all gRPC services
func (s *GRPCServer) registerServices() error {
	// Register Product Command Service
	productv1.RegisterProductCommandServiceServer(s.grpcServer, s.productCommandHandler)

	// Register Product Query Service
	productv1.RegisterProductQueryServiceServer(s.grpcServer, s.productQueryHandler)

	// Register Auth Service
	authv1.RegisterAuthServiceServer(s.grpcServer, s.authHandler)

	// Register reflection for debugging
	reflection.Register(s.grpcServer)

	s.logger.Info("gRPC services registered",
		"services", []string{"ProductCommandService", "ProductQueryService", "AuthService", "HealthCheck"})

	return nil
}

// startServer starts the gRPC server
func (s *GRPCServer) startServer() error {
	// Create listener
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", s.port, err)
	}

	// Start server in goroutine
	go func() {
		if err := s.grpcServer.Serve(lis); err != nil {
			s.logger.Error("gRPC server error", "error", err)
		}
	}()

	return nil
}

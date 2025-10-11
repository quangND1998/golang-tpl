package gateways

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	grpcstatus "google.golang.org/grpc/status"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server/connections"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/server/middleware"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
	authv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/auth/v1"
	productv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/product/v1"
)

// PrivateGateway handles private HTTP requests (partner clients)
type PrivateGateway struct {
	port        int
	config      *config.Config
	logger      *logger.Logger
	httpEngine  *gin.Engine
	httpServer  *http.Server
	grpcManager *connections.GRPCManager
}

// NewPrivateGateway creates a new private HTTP gateway
func NewPrivateGateway(
	cfg *config.Config,
	logger *logger.Logger,
) *PrivateGateway {
	return &PrivateGateway{
		port:   cfg.Server.PrivatePort,
		config: cfg,
		logger: logger,
	}
}

// Start starts the private HTTP gateway
func (g *PrivateGateway) Start() error {
	g.logger.Info("Starting private HTTP gateway", "port", g.port)

	// Setup gRPC connection manager
	if err := g.setupGRPCConnectionManager(); err != nil {
		return fmt.Errorf("failed to setup gRPC connection manager: %w", err)
	}

	// Setup HTTP engine
	if err := g.setupHTTPEngine(); err != nil {
		return fmt.Errorf("failed to setup HTTP engine: %w", err)
	}

	// Register gRPC gateway routes
	if err := g.registerGRPCGatewayRoutes(); err != nil {
		return fmt.Errorf("failed to register gRPC gateway routes: %w", err)
	}

	// Start HTTP server
	if err := g.startHTTPServer(); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}

	g.logger.Info("Private HTTP Gateway started", "port", g.port, "target", "internal-grpc-server")
	return nil
}

// Shutdown gracefully shuts down the private HTTP gateway
func (g *PrivateGateway) Shutdown(ctx context.Context) error {
	g.logger.Info("Shutting down private HTTP gateway")

	if g.httpServer != nil {
		if err := g.httpServer.Shutdown(ctx); err != nil {
			g.logger.Error("Failed to shutdown HTTP server", "error", err)
			return err
		}
	}

	if g.grpcManager != nil {
		if err := g.grpcManager.Shutdown(ctx); err != nil {
			g.logger.Error("Failed to shutdown gRPC connection manager", "error", err)
			return err
		}
	}

	g.logger.Info("Private HTTP gateway shutdown completed")
	return nil
}

// setupGRPCConnectionManager sets up the gRPC connection manager
func (g *PrivateGateway) setupGRPCConnectionManager() error {
	g.grpcManager = connections.NewGRPCManager(
		fmt.Sprintf("localhost:%d", g.config.Server.InternalPort),
		g.config,
		g.logger,
	)

	if err := g.grpcManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize gRPC connection manager: %w", err)
	}

	g.logger.Info("Connected to internal gRPC server with connection manager",
		"address", fmt.Sprintf("localhost:%d", g.config.Server.InternalPort),
		"max_connections", 50,
		"initial_connections", 10)

	return nil
}

// setupHTTPEngine sets up the HTTP engine with middleware
func (g *PrivateGateway) setupHTTPEngine() error {
	// Create Gin engine
	g.httpEngine = gin.New()

	// Add middleware
	g.httpEngine.Use(middleware.RequestIDMiddleware())
	g.httpEngine.Use(middleware.LoggerMiddleware(g.logger))
	g.httpEngine.Use(middleware.RecoveryMiddleware())
	g.httpEngine.Use(middleware.APIAuthMiddleware()) // API Key authentication for partners

	// Add health check endpoint
	g.httpEngine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "private-gateway"})
	})

	return nil
}

// registerGRPCGatewayRoutes registers gRPC gateway routes
func (g *PrivateGateway) registerGRPCGatewayRoutes() error {
	// Create gRPC gateway mux with metadata injection
	mux := runtime.NewServeMux(
		runtime.WithMetadata(g.injectPrivateMetadata),
		runtime.WithErrorHandler(g.handleGatewayError),
	)

	// Get gRPC connection
	_, err := g.grpcManager.GetConnection()
	if err != nil {
		return fmt.Errorf("failed to get gRPC connection: %w", err)
	}

	// Setup gRPC connection options
	ctx := context.Background()
	endpoint := fmt.Sprintf("localhost:%d", g.config.Server.InternalPort)
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// Register Product Command Service
	if err := productv1.RegisterProductCommandServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register ProductCommandService: %w", err)
	}

	// Register Product Query Service
	if err := productv1.RegisterProductQueryServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register ProductQueryService: %w", err)
	}

	// Register Auth Service
	if err := authv1.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return fmt.Errorf("failed to register AuthService: %w", err)
	}

	g.logger.Info("gRPC Gateway services registered for private access",
		"services", []string{"ProductCommandService", "ProductQueryService", "AuthService"})

	// Add gRPC gateway routes to Gin
	g.httpEngine.Any("/api/private/*path", gin.WrapH(mux))

	g.logger.Info("Private HTTP Gateway routes registered", "port", g.port)
	return nil
}

// injectPrivateMetadata injects metadata for private HTTP gateway
func (g *PrivateGateway) injectPrivateMetadata(ctx context.Context, req *http.Request) metadata.MD {
	// Create metadata map
	md := make(map[string]string)
	
	// Set x-source to identify this as private HTTP request
	md["x-source"] = "private-http"
	
	// Extract API key from X-API-Key header
	apiKey := req.Header.Get("X-API-Key")
	if apiKey != "" {
		md["x-apikey"] = apiKey
		g.logger.Debug("Injected API key for private request", "path", req.URL.Path)
	}
	
	// Extract API key from Authorization header as fallback
	authHeader := req.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "ApiKey ") {
		apiKey := strings.TrimPrefix(authHeader, "ApiKey ")
		md["x-apikey"] = apiKey
		g.logger.Debug("Injected API key from Authorization header", "path", req.URL.Path)
	}
	
	g.logger.Debug("Injected metadata for private request", 
		"path", req.URL.Path, 
		"x-source", md["x-source"],
		"has-apikey", md["x-apikey"] != "",
	)
	
	return metadata.New(md)
}

// handleGatewayError handles gRPC gateway errors
func (g *PrivateGateway) handleGatewayError(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	g.logger.Error("gRPC Gateway error", "error", err, "path", r.URL.Path)
	
	// Set appropriate HTTP status code
	status := http.StatusInternalServerError
	if st, ok := grpcstatus.FromError(err); ok {
		switch st.Code() {
		case codes.Unauthenticated:
			status = http.StatusUnauthorized
		case codes.PermissionDenied:
			status = http.StatusForbidden
		case codes.NotFound:
			status = http.StatusNotFound
		case codes.InvalidArgument:
			status = http.StatusBadRequest
		}
	}
	
	w.WriteHeader(status)
	w.Write([]byte(fmt.Sprintf(`{"error":"%s"}`, err.Error())))
}

// startHTTPServer starts the HTTP server
func (g *PrivateGateway) startHTTPServer() error {
	g.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", g.port),
		Handler:      g.httpEngine,
		ReadTimeout:  g.config.Server.ReadTimeout,
		WriteTimeout: g.config.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		if err := g.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			g.logger.Error("HTTP server error", "error", err)
		}
	}()

	return nil
}

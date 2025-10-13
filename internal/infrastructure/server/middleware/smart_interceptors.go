package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	appservice "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// SmartInterceptors implements authentication routing based on x-source metadata
// According to @flow-api.ini:
// - "public-http" → Validate JWT
// - "private-http" → Validate API-Key  
// - "direct-grpc" → Validate API-Key
type SmartInterceptors struct {
	logger        *logger.Logger
	authService   *appservice.AuthService
}

// NewSmartInterceptors creates a new smart interceptors instance
func NewSmartInterceptors(logger *logger.Logger, authService *appservice.AuthService) *SmartInterceptors {
	logger.Info("Smart Interceptors initialized", "auth_service_available", authService != nil)
	return &SmartInterceptors{
		logger:      logger,
		authService: authService,
	}
}

// UnaryInterceptor implements smart routing for unary RPC calls
func (s *SmartInterceptors) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Get metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			s.logger.Warn("No metadata found in context", "method", info.FullMethod)
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get x-source from metadata
		sourceValues := md.Get("x-source")
		if len(sourceValues) == 0 {
			s.logger.Warn("No x-source found in metadata", "method", info.FullMethod)
			return nil, status.Error(codes.Unauthenticated, "missing x-source")
		}

		source := sourceValues[0]
		s.logger.Debug("Processing request with x-source", "source", source, "method", info.FullMethod)

		// Route based on x-source
		switch source {
		case "public-http":
			return s.handlePublicHTTP(ctx, req, info, handler)
		case "private-http":
			return s.handlePrivateHTTP(ctx, req, info, handler)
		case "direct-grpc":
			return s.handleDirectGRPC(ctx, req, info, handler)
		default:
			s.logger.Warn("Unknown x-source", "source", source, "method", info.FullMethod)
			return nil, status.Error(codes.InvalidArgument, "invalid x-source")
		}
	}
}

// StreamInterceptor implements smart routing for streaming RPC calls
func (s *SmartInterceptors) StreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		// Get metadata from context
		md, ok := metadata.FromIncomingContext(ss.Context())
		if !ok {
			s.logger.Warn("No metadata found in stream context", "method", info.FullMethod)
			return status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get x-source from metadata
		sourceValues := md.Get("x-source")
		if len(sourceValues) == 0 {
			s.logger.Warn("No x-source found in stream metadata", "method", info.FullMethod)
			return status.Error(codes.Unauthenticated, "missing x-source")
		}

		source := sourceValues[0]
		s.logger.Debug("Processing stream with x-source", "source", source, "method", info.FullMethod)

		// Route based on x-source
		switch source {
		case "public-http":
			return s.handlePublicHTTPStream(srv, ss, info, handler)
		case "private-http":
			return s.handlePrivateHTTPStream(srv, ss, info, handler)
		case "direct-grpc":
			return s.handleDirectGRPCStream(srv, ss, info, handler)
		default:
			s.logger.Warn("Unknown x-source in stream", "source", source, "method", info.FullMethod)
			return status.Error(codes.InvalidArgument, "invalid x-source")
		}
	}
}

// handlePublicHTTP handles requests from public HTTP gateway (port 8080)
// Validates JWT token from x-jwt header (skip for auth endpoints)
func (s *SmartInterceptors) handlePublicHTTP(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	s.logger.Debug("Handling public HTTP request", "method", info.FullMethod)

	// Skip authentication for auth service endpoints
	if strings.Contains(info.FullMethod, "AuthService") {
		s.logger.Debug("Skipping authentication for auth service", "method", info.FullMethod)
		return handler(ctx, req)
	}

	// Get JWT token from metadata
	md, _ := metadata.FromIncomingContext(ctx)
	jwtValues := md.Get("x-jwt")
	if len(jwtValues) == 0 {
		s.logger.Warn("No JWT token found for public HTTP request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "JWT token required for public access")
	}

	jwtToken := jwtValues[0]
	if jwtToken == "" {
		s.logger.Warn("Empty JWT token for public HTTP request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "JWT token required for public access")
	}

	// Validate JWT token
	claims, err := s.authService.ValidateJWT(jwtToken)
	if err != nil {
		s.logger.Warn("JWT validation failed for public HTTP request", 
			"method", info.FullMethod, 
			"error", err,
			"token_length", len(jwtToken),
			"auth_service_available", s.authService != nil)
		return nil, status.Error(codes.Unauthenticated, "invalid JWT token")
	}

	// Add user ID to context for business logic
	ctx = context.WithValue(ctx, "user_id", claims.UserID)
	s.logger.Debug("JWT validated successfully", "user_id", claims.UserID, "method", info.FullMethod)

	// Call the next handler
	return handler(ctx, req)
}

// handlePrivateHTTP handles requests from private HTTP gateway (port 8081)
// Validates API key from x-apikey header
func (s *SmartInterceptors) handlePrivateHTTP(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	s.logger.Debug("Handling private HTTP request", "method", info.FullMethod)

	// Get API key from metadata
	md, _ := metadata.FromIncomingContext(ctx)
	apiKeyValues := md.Get("x-apikey")
	if len(apiKeyValues) == 0 {
		s.logger.Warn("No API key found for private HTTP request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "API key required for private access")
	}

	apiKey := apiKeyValues[0]
	if apiKey == "" {
		s.logger.Warn("Empty API key for private HTTP request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "API key required for private access")
	}

	// Validate API key
	keyInfo, err := s.authService.ValidateAPIKey(apiKey)
	if err != nil {
		s.logger.Warn("API key validation failed for private HTTP request", 
			"method", info.FullMethod, 
			"error", err,
			"api_key_length", len(apiKey),
			"auth_service_available", s.authService != nil)
		return nil, status.Error(codes.Unauthenticated, "invalid API key")
	}

	// Add client ID to context for business logic
	ctx = context.WithValue(ctx, "client_id", keyInfo.KeyID)
	s.logger.Debug("API key validated successfully", "client_id", keyInfo.KeyID, "method", info.FullMethod)

	// Call the next handler
	return handler(ctx, req)
}

// handleDirectGRPC handles direct gRPC requests (port 9090)
// Validates API key from x-apikey header
func (s *SmartInterceptors) handleDirectGRPC(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	s.logger.Debug("Handling direct gRPC request", "method", info.FullMethod)

	// Get API key from metadata
	md, _ := metadata.FromIncomingContext(ctx)
	apiKeyValues := md.Get("x-apikey")
	if len(apiKeyValues) == 0 {
		s.logger.Warn("No API key found for direct gRPC request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "API key required for direct gRPC access")
	}

	apiKey := apiKeyValues[0]
	if apiKey == "" {
		s.logger.Warn("Empty API key for direct gRPC request", "method", info.FullMethod)
		return nil, status.Error(codes.Unauthenticated, "API key required for direct gRPC access")
	}

	// Validate API key
	keyInfo, err := s.authService.ValidateAPIKey(apiKey)
	if err != nil {
		s.logger.Warn("API key validation failed for direct gRPC request", 
			"method", info.FullMethod, 
			"error", err,
			"api_key_length", len(apiKey),
			"auth_service_available", s.authService != nil)
		return nil, status.Error(codes.Unauthenticated, "invalid API key")
	}

	// Add client ID to context for business logic
	ctx = context.WithValue(ctx, "client_id", keyInfo.KeyID)
	s.logger.Debug("API key validated successfully for direct gRPC", "client_id", keyInfo.KeyID, "method", info.FullMethod)

	// Call the next handler
	return handler(ctx, req)
}

// Stream handlers (similar logic for streaming RPCs)
func (s *SmartInterceptors) handlePublicHTTPStream(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	// Similar logic as handlePublicHTTP but for streams
	// Implementation would be similar to unary version
	return handler(srv, ss)
}

func (s *SmartInterceptors) handlePrivateHTTPStream(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	// Similar logic as handlePrivateHTTP but for streams
	// Implementation would be similar to unary version
	return handler(srv, ss)
}

func (s *SmartInterceptors) handleDirectGRPCStream(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	// Similar logic as handleDirectGRPC but for streams
	// Implementation would be similar to unary version
	return handler(srv, ss)
}

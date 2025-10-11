package middleware

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// MetadataInjectionInterceptor injects metadata from HTTP headers to gRPC context
// This enables Smart Interceptors to route requests based on x-source
type MetadataInjectionInterceptor struct {
	logger *logger.Logger
}

// NewMetadataInjectionInterceptor creates a new metadata injection interceptor
func NewMetadataInjectionInterceptor(logger *logger.Logger) *MetadataInjectionInterceptor {
	return &MetadataInjectionInterceptor{
		logger: logger,
	}
}

// UnaryInterceptor injects metadata from HTTP headers to gRPC context
func (m *MetadataInjectionInterceptor) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Get existing metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}

		// Create new metadata map to avoid modifying the original
		newMD := make(map[string]string)
		
		// Copy existing metadata
		for key, values := range md {
			if len(values) > 0 {
				newMD[key] = values[0]
			}
		}

		// Inject x-source if not present (for direct gRPC calls)
		if _, exists := newMD["x-source"]; !exists {
			newMD["x-source"] = "direct-grpc"
			m.logger.Debug("Injected x-source metadata", "source", "direct-grpc", "method", info.FullMethod)
		}

		// Log metadata for debugging
		m.logger.Debug("Processing request with metadata", 
			"method", info.FullMethod,
			"x-source", newMD["x-source"],
			"x-jwt", m.maskSensitive(newMD["x-jwt"]),
			"x-apikey", m.maskSensitive(newMD["x-apikey"]),
		)

		// Create new context with enriched metadata
		newCtx := metadata.NewIncomingContext(ctx, metadata.New(newMD))

		// Call the next handler
		return handler(newCtx, req)
	}
}

// StreamInterceptor injects metadata from HTTP headers to gRPC context for streaming
func (m *MetadataInjectionInterceptor) StreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		// Get existing metadata from context
		md, ok := metadata.FromIncomingContext(ss.Context())
		if !ok {
			md = metadata.New(nil)
		}

		// Create new metadata map
		newMD := make(map[string]string)
		
		// Copy existing metadata
		for key, values := range md {
			if len(values) > 0 {
				newMD[key] = values[0]
			}
		}

		// Inject x-source if not present
		if _, exists := newMD["x-source"]; !exists {
			newMD["x-source"] = "direct-grpc"
			m.logger.Debug("Injected x-source metadata for stream", "source", "direct-grpc", "method", info.FullMethod)
		}

		// Log metadata for debugging
		m.logger.Debug("Processing stream with metadata", 
			"method", info.FullMethod,
			"x-source", newMD["x-source"],
			"x-jwt", m.maskSensitive(newMD["x-jwt"]),
			"x-apikey", m.maskSensitive(newMD["x-apikey"]),
		)

		// Create new context with enriched metadata
		newCtx := metadata.NewIncomingContext(ss.Context(), metadata.New(newMD))

		// Create a new stream with the enriched context
		wrappedStream := &wrappedServerStream{
			ServerStream: ss,
			ctx:          newCtx,
		}

		// Call the next handler
		return handler(srv, wrappedStream)
	}
}

// wrappedServerStream wraps grpc.ServerStream to provide custom context
type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the custom context
func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

// maskSensitive masks sensitive data for logging
func (m *MetadataInjectionInterceptor) maskSensitive(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 8 {
		return "***"
	}
	return value[:4] + "***" + value[len(value)-4:]
}

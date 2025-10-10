package middleware

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// GRPCUnaryInterceptor provides logging and error handling for unary gRPC calls
func GRPCUnaryInterceptor(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// Log request
		log.Info("gRPC Request",
			"method", info.FullMethod,
			"start_time", start,
		)

		// Call handler
		resp, err := handler(ctx, req)

		// Calculate duration
		duration := time.Since(start)

		// Log response
		if err != nil {
			log.Error("gRPC Error",
				"method", info.FullMethod,
				"duration", duration,
				"error", err,
			)
		} else {
			log.Info("gRPC Response",
				"method", info.FullMethod,
				"duration", duration,
			)
		}

		return resp, err
	}
}

// GRPCStreamInterceptor provides logging and error handling for streaming gRPC calls
func GRPCStreamInterceptor(log *logger.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		// Log request
		log.Info("gRPC Stream Request",
			"method", info.FullMethod,
			"start_time", start,
		)

		// Call handler
		err := handler(srv, ss)

		// Calculate duration
		duration := time.Since(start)

		// Log response
		if err != nil {
			log.Error("gRPC Stream Error",
				"method", info.FullMethod,
				"duration", duration,
				"error", err,
			)
		} else {
			log.Info("gRPC Stream Response",
				"method", info.FullMethod,
				"duration", duration,
			)
		}

		return err
	}
}

// GRPCErrorHandler provides centralized error handling for gRPC
func GRPCErrorHandler(err error) error {
	// Convert common errors to gRPC status
	switch err {
	case context.DeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, "Request timeout")
	case context.Canceled:
		return status.Error(codes.Canceled, "Request canceled")
	default:
		// Return original error if it's already a gRPC status
		if _, ok := status.FromError(err); ok {
			return err
		}
		// Convert unknown errors to internal error
		return status.Error(codes.Internal, "Internal server error")
	}
}

package server

import (
	"context"
	"fmt"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	grpchandlers "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/interfaces/grpc"
	authv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/auth/v1"
	productv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/product/v1"
)

// ServiceRegistrar registers a gRPC service to server
type ServiceRegistrar func(*grpc.Server) error

// GatewayRegistrar registers a gRPC Gateway handler
type GatewayRegistrar func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

// ServiceHandlers contains all gRPC service handlers
type ServiceHandlers struct {
	ProductCommandHandler *grpchandlers.ProductCommandHandler
	ProductQueryHandler   *grpchandlers.ProductQueryHandler
	AuthHandler           *grpchandlers.AuthHandler
}

func AllGRPCServices(handlers *ServiceHandlers) []ServiceRegistrar {
	return []ServiceRegistrar{
		// Product Command Service
		func(s *grpc.Server) error {
			productv1.RegisterProductCommandServiceServer(s, handlers.ProductCommandHandler)
			return nil
		},
		// Product Query Service
		func(s *grpc.Server) error {
			productv1.RegisterProductQueryServiceServer(s, handlers.ProductQueryHandler)
			return nil
		},
		// Auth Service
		func(s *grpc.Server) error {
			authv1.RegisterAuthServiceServer(s, handlers.AuthHandler)
			return nil
		},
	}
}

// AllGatewayServices returns all gRPC Gateway registrars
// ⭐ CHỈ CẦN THÊM VÀO ĐÂY KHI CÓ SERVICE MỚI!
func AllGatewayServices() []GatewayRegistrar {
	return []GatewayRegistrar{
		productv1.RegisterProductCommandServiceHandlerFromEndpoint,
		productv1.RegisterProductQueryServiceHandlerFromEndpoint,
		authv1.RegisterAuthServiceHandlerFromEndpoint,

		// 🚀 Thêm service mới ở đây:
		// Example: Order Service
		// orderv1.RegisterOrderServiceHandlerFromEndpoint,
	}
}

func RegisterAllGRPCServices(handlers *ServiceHandlers, server *grpc.Server) error {
	services := AllGRPCServices(handlers)

	for i, registrar := range services {
		if err := registrar(server); err != nil {
			return fmt.Errorf("failed to register gRPC service %d: %w", i, err)
		}
	}

	return nil
}

// RegisterAllGatewayServices registers all gRPC Gateway handlers
func RegisterAllGatewayServices(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	registrars := AllGatewayServices()

	for i, registrar := range registrars {
		if err := registrar(ctx, mux, endpoint, opts); err != nil {
			return fmt.Errorf("failed to register gateway service %d: %w", i, err)
		}
	}

	return nil
}

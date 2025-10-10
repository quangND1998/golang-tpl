package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/dto"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/usecase"
	domainerrors "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/errors"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
	productv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/product/v1"
)

// ProductQueryHandler implements ProductQueryServiceServer (Interface/Adapter layer)
// Chỉ xử lý QUERY operations (Get, List)
type ProductQueryHandler struct {
	productv1.UnimplementedProductQueryServiceServer
	productQueryUseCase usecase.ProductQueryUseCase
	logger              *logger.Logger
}

// NewProductQueryHandler creates a new product query handler
func NewProductQueryHandler(productQueryUseCase usecase.ProductQueryUseCase, logger *logger.Logger) *ProductQueryHandler {
	return &ProductQueryHandler{
		productQueryUseCase: productQueryUseCase,
		logger:              logger,
	}
}

// GetProduct handles product retrieval query
func (h *ProductQueryHandler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	h.logger.Info("Getting product", "id", req.Id)

	// Convert gRPC request to DTO
	query := dto.GetProductQuery{
		ID: req.Id,
	}

	// Call use case
	response, err := h.productQueryUseCase.GetProduct(ctx, query)
	if err != nil {
		h.logger.Error("Failed to get product", "error", err)
		return nil, h.handleError(err)
	}

	// Convert DTO to gRPC response
	return &productv1.GetProductResponse{
		Product: &productv1.Product{
			Id:          response.ID,
			Name:        response.Name,
			Description: response.Description,
			Price:       response.Price,
			Currency:    response.Currency,
			Category:    response.Category,
			Stock:       int32(response.Stock),
			Status:      response.Status,
			CreatedAt:   timestamppb.New(response.CreatedAt),
			UpdatedAt:   timestamppb.New(response.UpdatedAt),
		},
	}, nil
}

// ListProducts handles product listing query
func (h *ProductQueryHandler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	h.logger.Info("Listing products", "category", req.Category, "limit", req.Limit)

	// Convert gRPC request to DTO
	query := dto.ListProductsQuery{
		Category: req.Category,
		Status:   model.ProductStatus(req.Status),
		MinPrice: req.MinPrice,
		MaxPrice: req.MaxPrice,
		Search:   req.Search,
		Limit:    int(req.Limit),
		Offset:   int(req.Offset),
	}

	// Call use case
	response, err := h.productQueryUseCase.ListProducts(ctx, query)
	if err != nil {
		h.logger.Error("Failed to list products", "error", err)
		return nil, h.handleError(err)
	}

	// Convert DTO to gRPC response
	products := make([]*productv1.Product, len(response.Products))
	for i, product := range response.Products {
		products[i] = &productv1.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Currency:    product.Currency,
			Category:    product.Category,
			Stock:       int32(product.Stock),
			Status:      product.Status,
			CreatedAt:   timestamppb.New(product.CreatedAt),
			UpdatedAt:   timestamppb.New(product.UpdatedAt),
		}
	}

	return &productv1.ListProductsResponse{
		Products: products,
		Total:    response.Total,
	}, nil
}

// handleError converts domain errors to gRPC status errors
func (h *ProductQueryHandler) handleError(err error) error {
	if err == nil {
		return nil
	}

	// Handle domain errors
	switch e := err.(type) {
	case *domainerrors.DomainError:
		switch e.Code {
		case domainerrors.ErrCodeProductNotFound:
			return status.Error(codes.NotFound, e.Message)
		case domainerrors.ErrCodeInvalidInput:
			return status.Error(codes.InvalidArgument, e.Message)
		case domainerrors.ErrCodeUnauthorized:
			return status.Error(codes.Unauthenticated, e.Message)
		case domainerrors.ErrCodeForbidden:
			return status.Error(codes.PermissionDenied, e.Message)
		default:
			return status.Error(codes.Internal, e.Message)
		}
	default:
		h.logger.Error("Unexpected error", "error", err)
		return status.Error(codes.Internal, "Internal server error")
	}
}

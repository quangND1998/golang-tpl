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

// ProductCommandHandler implements ProductCommandServiceServer (Interface/Adapter layer)
// Chỉ xử lý COMMAND operations (Create, Update, Delete, AddStock)
type ProductCommandHandler struct {
	productv1.UnimplementedProductCommandServiceServer
	productCommandUseCase usecase.ProductCommandUseCase
	logger                *logger.Logger
}

// NewProductCommandHandler creates a new product command handler
func NewProductCommandHandler(productCommandUseCase usecase.ProductCommandUseCase, logger *logger.Logger) *ProductCommandHandler {
	return &ProductCommandHandler{
		productCommandUseCase: productCommandUseCase,
		logger:                logger,
	}
}

// CreateProduct handles product creation command
func (h *ProductCommandHandler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	h.logger.Info("Creating product", "name", req.Name)

	// Convert gRPC request to DTO
	cmd := dto.CreateProductCommand{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Category:    req.Category,
		Stock:       int(req.Stock),
		UserID:      req.UserId,
	}

	// Call use case
	response, err := h.productCommandUseCase.CreateProduct(ctx, cmd)
	if err != nil {
		h.logger.Error("Failed to create product", "error", err)
		return nil, h.handleError(err)
	}

	// Convert DTO to gRPC response
	return &productv1.CreateProductResponse{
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

// UpdateProduct handles product update command
func (h *ProductCommandHandler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductResponse, error) {
	h.logger.Info("Updating product", "id", req.Id)

	// Convert gRPC request to DTO
	cmd := dto.UpdateProductCommand{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Category:    req.Category,
		Stock:       int(req.Stock),
		Status:      model.ProductStatus(req.Status),
		UserID:      req.UserId,
	}

	// Call use case
	response, err := h.productCommandUseCase.UpdateProduct(ctx, cmd)
	if err != nil {
		h.logger.Error("Failed to update product", "error", err)
		return nil, h.handleError(err)
	}

	// Convert DTO to gRPC response
	return &productv1.UpdateProductResponse{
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

// DeleteProduct handles product deletion command
func (h *ProductCommandHandler) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*productv1.DeleteProductResponse, error) {
	h.logger.Info("Deleting product", "id", req.Id)

	// Convert gRPC request to DTO
	cmd := dto.DeleteProductCommand{
		ID:     req.Id,
		UserID: req.UserId,
	}

	// Call use case
	err := h.productCommandUseCase.DeleteProduct(ctx, cmd)
	if err != nil {
		h.logger.Error("Failed to delete product", "error", err)
		return nil, h.handleError(err)
	}

	return &productv1.DeleteProductResponse{
		Success: true,
		Message: "Product deleted successfully",
	}, nil
}

// AddStock handles stock addition command
func (h *ProductCommandHandler) AddStock(ctx context.Context, req *productv1.AddStockRequest) (*productv1.AddStockResponse, error) {
	h.logger.Info("Adding stock to product", "product_id", req.ProductId, "quantity", req.Quantity)

	// Convert gRPC request to DTO
	cmd := dto.AddStockCommand{
		ProductID:  req.ProductId,
		Quantity:   int(req.Quantity),
		SupplierID: req.SupplierId,
		UserID:     req.UserId,
	}

	// Call use case
	err := h.productCommandUseCase.AddStock(ctx, cmd)
	if err != nil {
		h.logger.Error("Failed to add stock", "error", err)
		return nil, h.handleError(err)
	}

	return &productv1.AddStockResponse{
		Success: true,
		Message: "Stock added successfully",
	}, nil
}

// handleError converts domain errors to gRPC status errors
func (h *ProductCommandHandler) handleError(err error) error {
	if err == nil {
		return nil
	}

	// Handle domain errors
	switch e := err.(type) {
	case *domainerrors.DomainError:
		switch e.Code {
		case domainerrors.ErrCodeProductNotFound:
			return status.Error(codes.NotFound, e.Message)
		case domainerrors.ErrCodeProductAlreadyExists:
			return status.Error(codes.AlreadyExists, e.Message)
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

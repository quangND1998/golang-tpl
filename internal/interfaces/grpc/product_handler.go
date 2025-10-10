package grpc

import (
	"context"
	"errors"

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

// ProductHandler implements ProductServiceServer (Interface/Adapter layer)
// Chỉ convert từ gRPC format sang domain format và ngược lại
type ProductHandler struct {
	productv1.UnimplementedProductServiceServer
	productUseCase usecase.ProductUseCase
	logger         *logger.Logger
}

// NewProductHandler creates a new product handler
func NewProductHandler(productUseCase usecase.ProductUseCase, logger *logger.Logger) *ProductHandler {
	return &ProductHandler{
		productUseCase: productUseCase,
		logger:         logger,
	}
}

// GetProduct retrieves a product by ID
func (h *ProductHandler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	// Input validation (adapter concern)
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is required")
	}

	// Build query DTO
	query := dto.GetProductQuery{
		ID: req.Id,
	}

	// Call application service (use case)
	response, err := h.productUseCase.GetProduct(ctx, query)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to get product", "error", err)
		return nil, mapDomainErrorToGRPC(err)
	}

	// Convert response DTO to gRPC
	return &productv1.GetProductResponse{
		Product: dtoToProto(response),
	}, nil
}

// ListProducts lists all products
func (h *ProductHandler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	// Build query DTO
	limit := int(req.Limit)
	if limit == 0 {
		limit = 20
	}

	query := dto.ListProductsQuery{
		Category: req.Category,
		Status:   model.ProductStatus(req.Status),
		MinPrice: req.MinPrice,
		MaxPrice: req.MaxPrice,
		Search:   req.Search,
		Limit:    limit,
		Offset:   int(req.Offset),
	}

	// Call application service (use case)
	response, err := h.productUseCase.ListProducts(ctx, query)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to list products", "error", err)
		return nil, mapDomainErrorToGRPC(err)
	}

	// Convert response DTOs to gRPC
	protoProducts := make([]*productv1.Product, 0, len(response.Products))
	for _, p := range response.Products {
		protoProducts = append(protoProducts, dtoToProto(p))
	}

	return &productv1.ListProductsResponse{
		Products: protoProducts,
		Total:    response.Total,
	}, nil
}

// CreateProduct creates a new product
func (h *ProductHandler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	// Input validation (adapter concern)
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "product name is required")
	}

	// Build command DTO
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	cmd := dto.CreateProductCommand{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    currency,
		Category:    req.Category,
		Stock:       int(req.Stock),
		UserID:      "system", // TODO: Extract from context/auth metadata
	}

	// Call application service (use case)
	response, err := h.productUseCase.CreateProduct(ctx, cmd)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to create product", "error", err)
		return nil, mapDomainErrorToGRPC(err)
	}

	// Convert response DTO to gRPC
	return &productv1.CreateProductResponse{
		Product: dtoToProto(response),
	}, nil
}

// UpdateProduct updates an existing product
func (h *ProductHandler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductResponse, error) {
	// Input validation (adapter concern)
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is required")
	}

	// Build command DTO
	cmd := dto.UpdateProductCommand{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Currency:    req.Currency,
		Category:    req.Category,
		Stock:       int(req.Stock),
		Status:      model.ProductStatus(req.Status),
		UserID:      "system", // TODO: Extract from context/auth metadata
	}

	// Call application service (use case)
	response, err := h.productUseCase.UpdateProduct(ctx, cmd)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to update product", "error", err)
		return nil, mapDomainErrorToGRPC(err)
	}

	// Convert response DTO to gRPC
	return &productv1.UpdateProductResponse{
		Product: dtoToProto(response),
	}, nil
}

// DeleteProduct deletes a product
func (h *ProductHandler) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*productv1.DeleteProductResponse, error) {
	// Input validation (adapter concern)
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is required")
	}

	// Build command DTO
	cmd := dto.DeleteProductCommand{
		ID:     req.Id,
		UserID: "system", // TODO: Extract from context/auth metadata
	}

	// Call application service (use case)
	err := h.productUseCase.DeleteProduct(ctx, cmd)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to delete product", "error", err)
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.DeleteProductResponse{
		Success: true,
	}, nil
}

// dtoToProto converts response DTO to protobuf
func dtoToProto(p *dto.ProductResponse) *productv1.Product {
	if p == nil {
		return nil
	}

	return &productv1.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Currency:    p.Currency,
		Category:    p.Category,
		Stock:       int32(p.Stock),
		Status:      p.Status,
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
}

// mapDomainErrorToGRPC maps domain errors to gRPC status codes
func mapDomainErrorToGRPC(err error) error {
	var domainErr *domainerrors.DomainError
	if !errors.As(err, &domainErr) {
		// Not a domain error, return internal error
		return status.Error(codes.Internal, err.Error())
	}

	// Map domain error codes to gRPC codes
	switch domainErr.Code {
	case domainerrors.ErrCodeProductNotFound:
		return status.Error(codes.NotFound, domainErr.Message)

	case domainerrors.ErrCodeProductAlreadyExists:
		return status.Error(codes.AlreadyExists, domainErr.Message)

	case domainerrors.ErrCodeInvalidProductName,
		domainerrors.ErrCodeInvalidCategory,
		domainerrors.ErrCodeInvalidPrice,
		domainerrors.ErrCodeInvalidCurrency,
		domainerrors.ErrCodeInvalidQuantity,
		domainerrors.ErrCodeInvalidInput:
		return status.Error(codes.InvalidArgument, domainErr.Message)

	case domainerrors.ErrCodeInsufficientStock,
		domainerrors.ErrCodeStockLimitExceeded,
		domainerrors.ErrCodePriceReductionExceeded,
		domainerrors.ErrCodePriceUnchanged,
		domainerrors.ErrCodeCannotActivate,
		domainerrors.ErrCodeCannotDeactivate,
		domainerrors.ErrCodeCannotDelete,
		domainerrors.ErrCodeCannotPurchase,
		domainerrors.ErrCodeQuantityLimitExceeded,
		domainerrors.ErrCodeProductDeleted,
		domainerrors.ErrCodeProductInactive:
		return status.Error(codes.FailedPrecondition, domainErr.Message)

	case domainerrors.ErrCodeUnauthorized:
		return status.Error(codes.Unauthenticated, domainErr.Message)

	case domainerrors.ErrCodeForbidden:
		return status.Error(codes.PermissionDenied, domainErr.Message)

	case domainerrors.ErrCodeConflict:
		return status.Error(codes.Aborted, domainErr.Message)

	default:
		return status.Error(codes.Internal, domainErr.Message)
	}
}

package service

import (
	"context"
	"fmt"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/dto"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/usecase"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
	domainservice "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// ProductApplicationService handles USE CASES (orchestration ONLY, NO business logic)
// Nó chỉ coordinate giữa domain objects, repositories, và infrastructure
type ProductApplicationService struct {
	productRepo      repository.ProductRepository
	activityRepo     repository.ActivityRepository
	productDomainSvc *domainservice.ProductDomainService
	logger           *logger.Logger
}

// Ensure ProductApplicationService implements use case interfaces
var _ usecase.ProductCommandUseCase = (*ProductApplicationService)(nil)
var _ usecase.ProductQueryUseCase = (*ProductApplicationService)(nil)
var _ usecase.ProductUseCase = (*ProductApplicationService)(nil)

// NewProductApplicationService creates a new application service
func NewProductApplicationService(
	productRepo repository.ProductRepository,
	activityRepo repository.ActivityRepository,
	productDomainSvc *domainservice.ProductDomainService,
	logger *logger.Logger,
) *ProductApplicationService {
	return &ProductApplicationService{
		productRepo:      productRepo,
		activityRepo:     activityRepo,
		productDomainSvc: productDomainSvc,
		logger:           logger,
	}
}

// CreateProduct use case: Tạo product mới
// Application logic: Orchestration ONLY
func (s *ProductApplicationService) CreateProduct(ctx context.Context, cmd dto.CreateProductCommand) (*dto.ProductResponse, error) {
	// 1. Logging (application concern)
	s.logger.InfoContext(ctx, "Executing CreateProduct use case",
		"name", cmd.Name,
		"category", cmd.Category,
		"user_id", cmd.UserID,
	)

	// 2. Check uniqueness (domain service)
	isUnique, err := s.productDomainSvc.IsProductNameUnique(ctx, cmd.Name, "")
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check name uniqueness", "error", err)
		return nil, fmt.Errorf("failed to validate product: %w", err)
	}
	if !isUnique {
		return nil, fmt.Errorf("product name already exists: %s", cmd.Name)
	}

	// 3. Create domain model (domain factory with business validation)
	product, err := model.NewProduct(
		cmd.Name,
		cmd.Description,
		cmd.Category,
		model.Money{Amount: cmd.Price, Currency: cmd.Currency},
		cmd.Stock,
	)
	if err != nil {
		// Business validation error from domain
		s.logger.ErrorContext(ctx, "Domain validation failed", "error", err)
		return nil, fmt.Errorf("invalid product data: %w", err)
	}

	// 4. Persist to database (infrastructure)
	if err := s.productRepo.Create(ctx, product); err != nil {
		s.logger.ErrorContext(ctx, "Failed to persist product", "error", err)
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// 5. Get domain events and publish them
	events := product.DomainEvents()
	for _, event := range events {
		// TODO: Publish to event bus (when needed)
		s.logger.DebugContext(ctx, "Domain event raised", "event_type", event.EventType())
	}

	// 6. Log activity (application concern - async)
	go s.logActivity(context.Background(), &repository.ActivityLog{
		EntityType: "product",
		EntityID:   product.ID,
		Action:     "created",
		UserID:     cmd.UserID,
		Metadata: map[string]interface{}{
			"name":     product.Name,
			"category": product.Category,
			"price":    product.Price.Amount,
		},
	})

	s.logger.InfoContext(ctx, "CreateProduct use case completed", "product_id", product.ID)

	// Convert to response DTO
	return dto.ToProductResponse(product), nil
}

// GetProduct use case: Lấy product by ID
func (s *ProductApplicationService) GetProduct(ctx context.Context, query dto.GetProductQuery) (*dto.ProductResponse, error) {
	s.logger.DebugContext(ctx, "Executing GetProduct query", "product_id", query.ID)

	// Simple query - just fetch from repository
	product, err := s.productRepo.FindByID(ctx, query.ID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get product", "error", err, "product_id", query.ID)
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Convert to response DTO
	return dto.ToProductResponse(product), nil
}

// UpdateProduct use case: Cập nhật product
func (s *ProductApplicationService) UpdateProduct(ctx context.Context, cmd dto.UpdateProductCommand) (*dto.ProductResponse, error) {
	s.logger.InfoContext(ctx, "Executing UpdateProduct use case", "product_id", cmd.ID, "user_id", cmd.UserID)

	// 1. Fetch existing product
	product, err := s.productRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// 2. Check name uniqueness if changed
	if product.Name != cmd.Name {
		isUnique, err := s.productDomainSvc.IsProductNameUnique(ctx, cmd.Name, cmd.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to validate product: %w", err)
		}
		if !isUnique {
			return nil, fmt.Errorf("product name already exists: %s", cmd.Name)
		}
	}

	// 3. Update information (domain method with business validation)
	if err := product.UpdateInformation(cmd.Name, cmd.Description, cmd.Category); err != nil {
		return nil, fmt.Errorf("failed to update information: %w", err)
	}

	// 4. Update price if changed (domain method with business validation)
	newPrice := model.Money{Amount: cmd.Price, Currency: cmd.Currency}
	if !product.Price.Equals(newPrice) {
		if err := product.UpdatePrice(newPrice); err != nil {
			return nil, fmt.Errorf("failed to update price: %w", err)
		}
	}

	// 5. Update status if changed
	if product.Status != cmd.Status {
		switch cmd.Status {
		case model.ProductStatusActive:
			if err := product.Activate(); err != nil {
				return nil, err
			}
		case model.ProductStatusInactive:
			if err := product.Deactivate("manual update"); err != nil {
				return nil, err
			}
		}
	}

	// 6. Persist changes
	if err := s.productRepo.Update(ctx, product); err != nil {
		s.logger.ErrorContext(ctx, "Failed to persist product update", "error", err, "product_id", cmd.ID)
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// 7. Publish domain events
	events := product.DomainEvents()
	for _, event := range events {
		s.logger.DebugContext(ctx, "Domain event raised", "event_type", event.EventType())
		// TODO: Publish to event bus
	}

	// 8. Log activity (async)
	go s.logActivity(context.Background(), &repository.ActivityLog{
		EntityType: "product",
		EntityID:   product.ID,
		Action:     "updated",
		UserID:     cmd.UserID,
		Metadata: map[string]interface{}{
			"fields_updated": []string{"name", "description", "price"},
		},
	})

	s.logger.InfoContext(ctx, "UpdateProduct use case completed", "product_id", product.ID)

	// Convert to response DTO
	return dto.ToProductResponse(product), nil
}

// ListProducts use case: Lấy danh sách products
func (s *ProductApplicationService) ListProducts(ctx context.Context, query dto.ListProductsQuery) (*dto.ProductListResponse, error) {
	s.logger.DebugContext(ctx, "Executing ListProducts query")

	// Convert query to repository filter
	filter := repository.ProductFilter{
		Category: query.Category,
		Status:   query.Status,
		MinPrice: query.MinPrice,
		MaxPrice: query.MaxPrice,
		Search:   query.Search,
		Limit:    query.Limit,
		Offset:   query.Offset,
	}

	// Fetch from repository
	products, err := s.productRepo.FindAll(ctx, filter)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list products", "error", err)
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	// Get count
	count, err := s.productRepo.Count(ctx, filter)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to count products", "error", err)
		count = int64(len(products))
	}

	// Convert to response DTO
	return dto.ToProductListResponse(products, count, query.Limit, query.Offset), nil
}

// DeleteProduct use case: Xóa product
func (s *ProductApplicationService) DeleteProduct(ctx context.Context, cmd dto.DeleteProductCommand) error {
	s.logger.InfoContext(ctx, "Executing DeleteProduct use case", "product_id", cmd.ID, "user_id", cmd.UserID)

	// 1. Fetch existing product
	product, err := s.productRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return fmt.Errorf("product not found: %w", err)
	}

	// 2. Check if can delete (domain service - business rule)
	if err := s.productDomainSvc.CanDeleteProduct(ctx, product); err != nil {
		return fmt.Errorf("cannot delete product: %w", err)
	}

	// 3. Mark as deleted (domain method)
	if err := product.Delete(); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// 4. Persist (soft delete by updating status, or hard delete)
	// For this example, we'll do hard delete
	if err := s.productRepo.Delete(ctx, cmd.ID); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete product", "error", err, "product_id", cmd.ID)
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// 5. Log activity (async)
	go s.logActivity(context.Background(), &repository.ActivityLog{
		EntityType: "product",
		EntityID:   cmd.ID,
		Action:     "deleted",
		UserID:     cmd.UserID,
	})

	s.logger.InfoContext(ctx, "DeleteProduct use case completed", "product_id", cmd.ID)
	return nil
}

// AddStock use case: Thêm stock (ví dụ về use case phức tạp hơn)
func (s *ProductApplicationService) AddStock(ctx context.Context, cmd dto.AddStockCommand) error {
	s.logger.InfoContext(ctx, "Executing AddStock use case", "product_id", cmd.ProductID, "quantity", cmd.Quantity)

	// 1. Fetch product
	product, err := s.productRepo.FindByID(ctx, cmd.ProductID)
	if err != nil {
		return fmt.Errorf("product not found: %w", err)
	}

	// 2. Validate replenishment (domain service - complex business rule)
	if err := s.productDomainSvc.ValidateStockReplenishment(product, cmd.Quantity, cmd.SupplierID); err != nil {
		return fmt.Errorf("stock replenishment validation failed: %w", err)
	}

	// 3. Add stock (domain method with business validation)
	if err := product.AddStock(cmd.Quantity); err != nil {
		return fmt.Errorf("failed to add stock: %w", err)
	}

	// 4. Persist
	if err := s.productRepo.Update(ctx, product); err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	// 5. Publish domain events
	events := product.DomainEvents()
	for _, event := range events {
		s.logger.DebugContext(ctx, "Domain event raised", "event_type", event.EventType())
		// TODO: Publish to event bus
	}

	// 6. Log activity
	go s.logActivity(context.Background(), &repository.ActivityLog{
		EntityType: "product",
		EntityID:   product.ID,
		Action:     "stock_added",
		UserID:     cmd.UserID,
		Metadata: map[string]interface{}{
			"quantity":    cmd.Quantity,
			"supplier_id": cmd.SupplierID,
		},
	})

	return nil
}

// logActivity logs activity to MongoDB (application concern)
// This is NOT business logic, just technical concern
func (s *ProductApplicationService) logActivity(ctx context.Context, activity *repository.ActivityLog) {
	if err := s.activityRepo.Log(ctx, activity); err != nil {
		s.logger.Error("Failed to log activity", "error", err)
	}
}

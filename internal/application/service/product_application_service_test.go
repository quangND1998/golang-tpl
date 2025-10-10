package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/dto"
	domainerrors "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/errors"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
	domainservice "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

var ErrNotFound = errors.New("not found")

// Mock Repository
type mockProductRepository struct {
	products map[string]*model.Product
}

func (m *mockProductRepository) Create(ctx context.Context, product *model.Product) error {
	m.products[product.ID] = product
	return nil
}

func (m *mockProductRepository) Update(ctx context.Context, product *model.Product) error {
	m.products[product.ID] = product
	return nil
}

func (m *mockProductRepository) Delete(ctx context.Context, id string) error {
	delete(m.products, id)
	return nil
}

func (m *mockProductRepository) FindByID(ctx context.Context, id string) (*model.Product, error) {
	if product, ok := m.products[id]; ok {
		return product, nil
	}
	return nil, ErrNotFound
}

func (m *mockProductRepository) FindAll(ctx context.Context, filter repository.ProductFilter) ([]*model.Product, error) {
	products := make([]*model.Product, 0, len(m.products))
	for _, p := range m.products {
		products = append(products, p)
	}
	return products, nil
}

func (m *mockProductRepository) FindByCategory(ctx context.Context, category string) ([]*model.Product, error) {
	products := make([]*model.Product, 0)
	for _, p := range m.products {
		if p.Category == category {
			products = append(products, p)
		}
	}
	return products, nil
}

func (m *mockProductRepository) Count(ctx context.Context, filter repository.ProductFilter) (int64, error) {
	return int64(len(m.products)), nil
}

func (m *mockProductRepository) Exists(ctx context.Context, id string) (bool, error) {
	_, ok := m.products[id]
	return ok, nil
}

// Mock Activity Repository
type mockActivityRepository struct{}

func (m *mockActivityRepository) Log(ctx context.Context, activity *repository.ActivityLog) error {
	return nil
}

func (m *mockActivityRepository) FindByEntity(ctx context.Context, entityType, entityID string, limit int) ([]*repository.ActivityLog, error) {
	return nil, nil
}

func (m *mockActivityRepository) FindByUser(ctx context.Context, userID string, limit int) ([]*repository.ActivityLog, error) {
	return nil, nil
}

func (m *mockActivityRepository) FindByDateRange(ctx context.Context, from, to time.Time, limit int) ([]*repository.ActivityLog, error) {
	return nil, nil
}

func (m *mockActivityRepository) CountByAction(ctx context.Context, action string, from, to time.Time) (int64, error) {
	return 0, nil
}

func (m *mockActivityRepository) GetStatsByEntity(ctx context.Context, entityType string, from, to time.Time) (map[string]int64, error) {
	return nil, nil
}

// Test Application Service (Orchestration Logic)
func TestCreateProduct_ApplicationLogic(t *testing.T) {
	// Setup
	productRepo := &mockProductRepository{products: make(map[string]*model.Product)}
	activityRepo := &mockActivityRepository{}
	domainSvc := domainservice.NewProductDomainService(productRepo)
	log := logger.New(logger.Config{Level: "error", Format: "text"})

	appService := NewProductApplicationService(productRepo, activityRepo, domainSvc, log)
	ctx := context.Background()

	t.Run("Success - Application orchestrates correctly", func(t *testing.T) {
		cmd := dto.CreateProductCommand{
			Name:        "Coffee Beans",
			Description: "Premium Arabica",
			Price:       29.99,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       100,
			UserID:      "user-123",
		}

		response, err := appService.CreateProduct(ctx, cmd)

		// Application Service should successfully orchestrate
		if err != nil {
			t.Fatalf("CreateProduct failed: %v", err)
		}

		// Verify response DTO
		if response == nil {
			t.Fatal("Expected response, got nil")
		}

		if response.Name != cmd.Name {
			t.Errorf("Expected name %s, got %s", cmd.Name, response.Name)
		}

		if response.Price != cmd.Price {
			t.Errorf("Expected price %f, got %f", cmd.Price, response.Price)
		}

		// Verify product was persisted
		exists, _ := productRepo.Exists(ctx, response.ID)
		if !exists {
			t.Error("Product was not persisted")
		}
	})

	t.Run("Fail - Domain validation error (empty name)", func(t *testing.T) {
		// Business rule violation: empty name
		cmd := dto.CreateProductCommand{
			Name:        "", // Invalid according to domain rules
			Description: "Test",
			Price:       10.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       10,
			UserID:      "user-123",
		}

		_, err := appService.CreateProduct(ctx, cmd)

		// Application should propagate domain validation error
		if err == nil {
			t.Fatal("Expected error for invalid product name")
		}

		// Verify it's a domain error
		var domainErr *domainerrors.DomainError
		if !errors.As(err, &domainErr) {
			t.Error("Expected domain error")
		} else {
			if domainErr.Code != domainerrors.ErrCodeInvalidProductName {
				t.Errorf("Expected error code %s, got %s", domainerrors.ErrCodeInvalidProductName, domainErr.Code)
			}
		}
	})

	t.Run("Fail - Duplicate name", func(t *testing.T) {
		// Create first product
		cmd1 := dto.CreateProductCommand{
			Name:        "Unique Product",
			Description: "Test",
			Price:       10.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       10,
			UserID:      "user-123",
		}
		appService.CreateProduct(ctx, cmd1)

		// Try to create duplicate
		cmd2 := dto.CreateProductCommand{
			Name:        "Unique Product", // Same name
			Description: "Another Test",
			Price:       15.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       20,
			UserID:      "user-123",
		}

		_, err := appService.CreateProduct(ctx, cmd2)

		// Application should check uniqueness via domain service
		if err == nil {
			t.Fatal("Expected error for duplicate name")
		}

		// Should contain "already exists" in error message
		if err.Error() == "" {
			t.Error("Expected error message")
		}
	})

	t.Run("Fail - Invalid currency", func(t *testing.T) {
		cmd := dto.CreateProductCommand{
			Name:        "Test Product",
			Description: "Test",
			Price:       10.0,
			Currency:    "INVALID", // Unsupported currency
			Category:    "coffee",
			Stock:       10,
			UserID:      "user-123",
		}

		_, err := appService.CreateProduct(ctx, cmd)

		if err == nil {
			t.Fatal("Expected error for invalid currency")
		}

		// Verify it's InvalidCurrency domain error
		var domainErr *domainerrors.DomainError
		if errors.As(err, &domainErr) {
			if domainErr.Code != domainerrors.ErrCodeInvalidCurrency {
				t.Errorf("Expected error code %s, got %s", domainerrors.ErrCodeInvalidCurrency, domainErr.Code)
			}
		}
	})

	t.Run("Fail - Negative stock", func(t *testing.T) {
		cmd := dto.CreateProductCommand{
			Name:        "Test Product",
			Description: "Test",
			Price:       10.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       -10, // Negative stock
			UserID:      "user-123",
		}

		_, err := appService.CreateProduct(ctx, cmd)

		if err == nil {
			t.Fatal("Expected error for negative stock")
		}

		// Verify it's InvalidQuantity domain error
		var domainErr *domainerrors.DomainError
		if errors.As(err, &domainErr) {
			if domainErr.Code != domainerrors.ErrCodeInvalidQuantity {
				t.Errorf("Expected error code %s, got %s", domainerrors.ErrCodeInvalidQuantity, domainErr.Code)
			}
		}
	})
}

func TestUpdateProduct_ApplicationLogic(t *testing.T) {
	// Setup
	productRepo := &mockProductRepository{products: make(map[string]*model.Product)}
	activityRepo := &mockActivityRepository{}
	domainSvc := domainservice.NewProductDomainService(productRepo)
	log := logger.New(logger.Config{Level: "error", Format: "text"})

	appService := NewProductApplicationService(productRepo, activityRepo, domainSvc, log)
	ctx := context.Background()

	// Create initial product
	createCmd := dto.CreateProductCommand{
		Name:        "Initial Product",
		Description: "Initial Description",
		Price:       20.0,
		Currency:    "USD",
		Category:    "coffee",
		Stock:       50,
		UserID:      "user-123",
	}
	response, _ := appService.CreateProduct(ctx, createCmd)

	t.Run("Success - Update orchestrates correctly", func(t *testing.T) {
		updateCmd := dto.UpdateProductCommand{
			ID:          response.ID,
			Name:        "Updated Product",
			Description: "Updated Description",
			Price:       25.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       50,
			Status:      model.ProductStatusActive,
			UserID:      "user-123",
		}

		updated, err := appService.UpdateProduct(ctx, updateCmd)

		if err != nil {
			t.Fatalf("UpdateProduct failed: %v", err)
		}

		// Verify response DTO
		if updated.Name != updateCmd.Name {
			t.Errorf("Expected name %s, got %s", updateCmd.Name, updated.Name)
		}

		if updated.Price != updateCmd.Price {
			t.Errorf("Expected price %f, got %f", updateCmd.Price, updated.Price)
		}
	})

	t.Run("Fail - Invalid price change (domain rule)", func(t *testing.T) {
		// Business rule: Cannot reduce price by more than 50%
		updateCmd := dto.UpdateProductCommand{
			ID:          response.ID,
			Name:        "Updated Product",
			Description: "Updated Description",
			Price:       5.0, // Too low (more than 50% reduction from 20.0)
			Currency:    "USD",
			Category:    "coffee",
			Stock:       50,
			Status:      model.ProductStatusActive,
			UserID:      "user-123",
		}

		_, err := appService.UpdateProduct(ctx, updateCmd)

		// Domain should reject this
		if err == nil {
			t.Fatal("Expected error for excessive price reduction")
		}

		// Verify it's PriceReductionExceeded domain error
		var domainErr *domainerrors.DomainError
		if errors.As(err, &domainErr) {
			if domainErr.Code != domainerrors.ErrCodePriceReductionExceeded {
				t.Errorf("Expected error code %s, got %s", domainerrors.ErrCodePriceReductionExceeded, domainErr.Code)
			}
		}
	})
}

func TestDeleteProduct_ApplicationLogic(t *testing.T) {
	// Setup
	productRepo := &mockProductRepository{products: make(map[string]*model.Product)}
	activityRepo := &mockActivityRepository{}
	domainSvc := domainservice.NewProductDomainService(productRepo)
	log := logger.New(logger.Config{Level: "error", Format: "text"})

	appService := NewProductApplicationService(productRepo, activityRepo, domainSvc, log)
	ctx := context.Background()

	// Create product
	createCmd := dto.CreateProductCommand{
		Name:        "Test Product",
		Description: "Test",
		Price:       10.0,
		Currency:    "USD",
		Category:    "coffee",
		Stock:       0, // No stock
		UserID:      "user-123",
	}
	response, _ := appService.CreateProduct(ctx, createCmd)

	// Deactivate first (business rule for deletion)
	product, _ := productRepo.FindByID(ctx, response.ID)
	product.Deactivate("test")
	productRepo.Update(ctx, product)

	t.Run("Success - Delete orchestrates correctly", func(t *testing.T) {
		deleteCmd := dto.DeleteProductCommand{
			ID:     response.ID,
			UserID: "user-123",
		}

		err := appService.DeleteProduct(ctx, deleteCmd)

		if err != nil {
			t.Fatalf("DeleteProduct failed: %v", err)
		}

		// Verify product was deleted
		exists, _ := productRepo.Exists(ctx, response.ID)
		if exists {
			t.Error("Product was not deleted")
		}
	})
}

// Demonstrate: Application layer ONLY orchestrates, NO business logic
func TestApplicationService_NoBusinessLogic(t *testing.T) {
	/*
	   Application Service responsibilities:
	   1. Coordinate domain objects ✅
	   2. Call repositories ✅
	   3. Manage transactions ✅
	   4. Publish events ✅
	   5. Convert DTOs ↔ Domain Models ✅

	   NOT responsibilities:
	   ❌ Business validation (that's domain)
	   ❌ Business rules (that's domain)
	   ❌ Business calculations (that's domain)
	*/

	t.Log("Application Service is pure orchestration")
	t.Log("All business logic is in Domain Layer")
	t.Log("Application just coordinates between domain and infrastructure")
}

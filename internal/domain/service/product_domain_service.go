package service

import (
	"context"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/errors"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/repository"
)

// ProductDomainService chứa BUSINESS LOGIC phức tạp
// mà không thuộc về một entity cụ thể
// hoặc cần tương tác giữa nhiều aggregates
type ProductDomainService struct {
	productRepo repository.ProductRepository
}

// NewProductDomainService creates a new domain service
func NewProductDomainService(productRepo repository.ProductRepository) *ProductDomainService {
	return &ProductDomainService{
		productRepo: productRepo,
	}
}

// CanDeleteProduct checks if a product can be deleted (Complex Business Rule)
// Ví dụ: Không thể xóa product nếu có pending orders
func (s *ProductDomainService) CanDeleteProduct(ctx context.Context, product *model.Product) error {
	// Business Rule: Cannot delete active product with stock
	if product.Status == model.ProductStatusActive && product.Stock > 0 {
		return errors.NewCannotDeleteError("cannot delete active product with remaining stock")
	}

	// Business Rule: Check if product has any pending orders
	// This would require checking with Order aggregate
	// For now, we'll just check the status

	if product.Status == model.ProductStatusDeleted {
		return errors.NewCannotDeleteError("product is already deleted")
	}

	return nil
}

// IsProductNameUnique checks if product name is unique (Business Rule)
func (s *ProductDomainService) IsProductNameUnique(ctx context.Context, name, excludeID string) (bool, error) {
	// Business Rule: Product names must be unique within a category
	// This is a domain service because it requires querying repository

	filter := repository.ProductFilter{
		Search: name,
		Limit:  1,
	}

	products, err := s.productRepo.FindAll(ctx, filter)
	if err != nil {
		return false, err
	}

	// Check if any product with same name exists (excluding current product)
	for _, p := range products {
		if p.Name == name && p.ID != excludeID {
			return false, nil
		}
	}

	return true, nil
}

// CalculateBulkDiscountPrice calculates price for bulk orders (Business Logic)
func (s *ProductDomainService) CalculateBulkDiscountPrice(product *model.Product, quantity int) (model.Money, error) {
	// Business Rule: Bulk discount tiers
	var discountPercent float64

	switch {
	case quantity >= 100:
		discountPercent = 15.0 // 15% discount for 100+ items
	case quantity >= 50:
		discountPercent = 10.0 // 10% discount for 50+ items
	case quantity >= 20:
		discountPercent = 5.0 // 5% discount for 20+ items
	default:
		discountPercent = 0.0 // No discount
	}

	return product.GetDiscountedPrice(discountPercent)
}

// CanApplyPromotion checks if promotion can be applied (Business Rule)
func (s *ProductDomainService) CanApplyPromotion(product *model.Product, promotionCode string) (bool, error) {
	// Business Rule: Promotion eligibility
	if product.Status != model.ProductStatusActive {
		return false, errors.NewProductInactiveError()
	}

	// Business Rule: Some categories not eligible for promotions
	excludedCategories := []string{"accessories"}
	if contains(excludedCategories, product.Category) {
		return false, errors.New(errors.ErrCodeInvalidInput, "Product category not eligible for promotions").
			WithDetails("category", product.Category)
	}

	// Business Rule: Minimum price for promotion
	const minPriceForPromotion = 10.0
	if product.Price.Amount < minPriceForPromotion {
		return false, errors.NewInvalidPriceError("product price too low for promotion")
	}

	return true, nil
}

// ValidateStockReplenishment validates stock replenishment request (Business Logic)
func (s *ProductDomainService) ValidateStockReplenishment(product *model.Product, quantity int, supplierID string) error {
	// Business Rule: Replenishment validation
	if quantity <= 0 {
		return errors.NewInvalidQuantityError("replenishment quantity must be positive")
	}

	// Business Rule: Minimum replenishment quantity
	const minReplenishment = 10
	if quantity < minReplenishment {
		return errors.NewInvalidQuantityError("replenishment quantity below minimum threshold")
	}

	// Business Rule: Cannot replenish deleted products
	if product.Status == model.ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	// Business Rule: Supplier validation (would check with Supplier aggregate)
	if supplierID == "" {
		return errors.NewInvalidInputError("supplier ID is required")
	}

	return nil
}

// ShouldReplenishStock checks if stock needs replenishment (Business Rule)
func (s *ProductDomainService) ShouldReplenishStock(product *model.Product) (bool, int) {
	// Business Rule: Reorder point calculation
	const reorderPoint = 20
	const reorderQuantity = 100

	if product.Stock <= reorderPoint {
		return true, reorderQuantity
	}

	return false, 0
}

// CompareProducts compares two products (Domain Logic)
func (s *ProductDomainService) CompareProducts(product1, product2 *model.Product) (string, error) {
	if product1.ID == product2.ID {
		return "same", nil
	}

	// Business Logic: Comparison criteria
	if product1.Price.Amount < product2.Price.Amount {
		return "product1_cheaper", nil
	} else if product1.Price.Amount > product2.Price.Amount {
		return "product2_cheaper", nil
	}

	return "same_price", nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/errors"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/event"
)

// Product là aggregate root trong DDD
// Chứa BUSINESS LOGIC thuần túy, không phụ thuộc infrastructure
type Product struct {
	ID          string
	Name        string
	Description string
	Price       Money
	Category    string
	Stock       int
	Status      ProductStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Domain Events (chưa publish)
	domainEvents []event.DomainEvent
}

// ProductStatus represents product status
type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusDeleted  ProductStatus = "deleted"
)

// Money is a value object representing monetary value
type Money struct {
	Amount   float64
	Currency string
}

// Validate validates Money value object (Business Rule)
func (m Money) Validate() error {
	if m.Amount < 0 {
		return errors.NewInvalidPriceError("amount cannot be negative")
	}
	if m.Currency == "" {
		return errors.NewInvalidPriceError("currency is required")
	}
	// Business Rule: Only support specific currencies
	supportedCurrencies := []string{"USD", "EUR", "GBP", "VND"}
	if !contains(supportedCurrencies, m.Currency) {
		return errors.NewInvalidCurrencyError(m.Currency)
	}
	return nil
}

// Equals checks if two Money values are equal
func (m Money) Equals(other Money) bool {
	return m.Amount == other.Amount && m.Currency == other.Currency
}

// NewProduct creates a new product (Factory method with BUSINESS VALIDATION)
func NewProduct(name, description, category string, price Money, stock int) (*Product, error) {
	// Business Rule: Name validation
	if err := validateProductName(name); err != nil {
		return nil, err
	}

	// Business Rule: Price validation
	if err := price.Validate(); err != nil {
		return nil, err
	}

	// Business Rule: Stock validation
	if stock < 0 {
		return nil, errors.NewInvalidQuantityError("stock cannot be negative")
	}

	// Business Rule: Category validation
	if err := validateCategory(category); err != nil {
		return nil, err
	}

	now := time.Now()
	product := &Product{
		ID:           uuid.New().String(),
		Name:         strings.TrimSpace(name),
		Description:  strings.TrimSpace(description),
		Price:        price,
		Category:     strings.ToLower(category),
		Stock:        stock,
		Status:       ProductStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		domainEvents: make([]event.DomainEvent, 0),
	}

	// Raise domain event (chưa publish, chỉ ghi nhận)
	product.addDomainEvent(event.NewProductCreatedEvent(
		product.ID,
		product.Name,
		product.Description,
		product.Category,
		product.Price.Amount,
		product.Price.Currency,
		product.Stock,
	))

	return product, nil
}

// UpdateInformation updates product basic information (Business Logic)
func (p *Product) UpdateInformation(name, description, category string) error {
	// Business Rule: Cannot update deleted product
	if p.Status == ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	// Business Rule: Name validation
	if err := validateProductName(name); err != nil {
		return err
	}

	// Business Rule: Category validation
	if err := validateCategory(category); err != nil {
		return err
	}

	p.Name = strings.TrimSpace(name)
	p.Description = strings.TrimSpace(description)
	p.Category = strings.ToLower(category)
	p.UpdatedAt = time.Now()

	return nil
}

// UpdatePrice updates product price (Business Logic with Domain Event)
func (p *Product) UpdatePrice(newPrice Money) error {
	// Business Rule: Cannot update deleted product
	if p.Status == ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	// Business Rule: Price validation
	if err := newPrice.Validate(); err != nil {
		return err
	}

	// Business Rule: Cannot change to same price
	if p.Price.Equals(newPrice) {
		return errors.NewPriceUnchangedError()
	}

	// Business Rule: Price change limit (example: không giảm quá 50%)
	if newPrice.Amount < p.Price.Amount*0.5 {
		return errors.NewPriceReductionExceededError(0.5)
	}

	oldPrice := p.Price
	p.Price = newPrice
	p.UpdatedAt = time.Now()

	// Raise domain event
	p.addDomainEvent(event.NewProductPriceUpdatedEvent(
		p.ID,
		oldPrice.Amount,
		newPrice.Amount,
		newPrice.Currency,
	))

	return nil
}

// AddStock increases product stock (Business Logic)
func (p *Product) AddStock(quantity int) error {
	// Business Rule: Quantity validation
	if quantity <= 0 {
		return errors.NewInvalidQuantityError("quantity must be positive")
	}

	// Business Rule: Cannot add stock to deleted product
	if p.Status == ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	// Business Rule: Maximum stock limit
	const maxStock = 10000
	if p.Stock+quantity > maxStock {
		return errors.NewStockLimitExceededError(maxStock, p.Stock+quantity)
	}

	oldStock := p.Stock
	p.Stock += quantity
	p.UpdatedAt = time.Now()

	// Raise domain event
	p.addDomainEvent(event.NewProductStockUpdatedEvent(
		p.ID,
		oldStock,
		p.Stock,
		quantity,
	))

	return nil
}

// ReduceStock decreases product stock (Business Logic)
func (p *Product) ReduceStock(quantity int) error {
	// Business Rule: Quantity validation
	if quantity <= 0 {
		return errors.NewInvalidQuantityError("quantity must be positive")
	}

	// Business Rule: Insufficient stock
	if p.Stock < quantity {
		return errors.NewInsufficientStockError(p.Stock, quantity)
	}

	// Business Rule: Cannot reduce stock of inactive product
	if p.Status != ProductStatusActive {
		return errors.NewProductInactiveError()
	}

	oldStock := p.Stock
	p.Stock -= quantity
	p.UpdatedAt = time.Now()

	// Raise domain event
	p.addDomainEvent(event.NewProductStockUpdatedEvent(
		p.ID,
		oldStock,
		p.Stock,
		-quantity,
	))

	return nil
}

// Deactivate marks product as inactive (Business Logic)
func (p *Product) Deactivate(reason string) error {
	// Business Rule: Already inactive
	if p.Status == ProductStatusInactive {
		return errors.NewCannotDeactivateError("product is already inactive")
	}

	// Business Rule: Cannot deactivate deleted product
	if p.Status == ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	p.Status = ProductStatusInactive
	p.UpdatedAt = time.Now()

	// Raise domain event
	p.addDomainEvent(event.NewProductDeactivatedEvent(p.ID, reason))

	return nil
}

// Activate marks product as active (Business Logic)
func (p *Product) Activate() error {
	// Business Rule: Already active
	if p.Status == ProductStatusActive {
		return errors.NewCannotActivateError("product is already active")
	}

	// Business Rule: Cannot activate deleted product
	if p.Status == ProductStatusDeleted {
		return errors.NewProductDeletedError()
	}

	// Business Rule: Must have stock to activate
	if p.Stock <= 0 {
		return errors.NewCannotActivateError("product must have stock")
	}

	p.Status = ProductStatusActive
	p.UpdatedAt = time.Now()

	return nil
}

// Delete marks product as deleted (Business Logic)
func (p *Product) Delete() error {
	// Business Rule: Already deleted
	if p.Status == ProductStatusDeleted {
		return errors.NewCannotDeleteError("product is already deleted")
	}

	// Business Rule: Cannot delete product with pending orders (giả sử)
	// This would be checked by domain service

	p.Status = ProductStatusDeleted
	p.UpdatedAt = time.Now()

	return nil
}

// IsAvailable checks if product is available for purchase (Business Query)
func (p *Product) IsAvailable() bool {
	return p.Status == ProductStatusActive && p.Stock > 0
}

// CanBePurchased checks if product can be purchased with quantity (Business Logic)
func (p *Product) CanBePurchased(quantity int) error {
	if !p.IsAvailable() {
		return errors.NewCannotPurchaseError("product is not available")
	}

	if quantity <= 0 {
		return errors.NewInvalidQuantityError("quantity must be positive")
	}

	if p.Stock < quantity {
		return errors.NewInsufficientStockError(p.Stock, quantity)
	}

	// Business Rule: Minimum purchase quantity
	const minPurchase = 1
	if quantity < minPurchase {
		return errors.NewInvalidQuantityError("quantity below minimum purchase requirement")
	}

	// Business Rule: Maximum purchase quantity per order
	const maxPurchase = 100
	if quantity > maxPurchase {
		return errors.NewQuantityLimitExceededError(maxPurchase, quantity)
	}

	return nil
}

// GetDiscountedPrice applies discount (Business Logic)
func (p *Product) GetDiscountedPrice(discountPercent float64) (Money, error) {
	// Business Rule: Discount validation
	if discountPercent < 0 || discountPercent > 100 {
		return Money{}, errors.NewInvalidPriceError("discount percentage must be between 0 and 100")
	}

	// Business Rule: Cannot discount inactive products
	if p.Status != ProductStatusActive {
		return Money{}, errors.NewProductInactiveError()
	}

	discountAmount := p.Price.Amount * (discountPercent / 100)
	finalPrice := p.Price.Amount - discountAmount

	return Money{
		Amount:   finalPrice,
		Currency: p.Price.Currency,
	}, nil
}

// DomainEvents returns and clears domain events
func (p *Product) DomainEvents() []event.DomainEvent {
	events := p.domainEvents
	p.domainEvents = make([]event.DomainEvent, 0)
	return events
}

// addDomainEvent adds a domain event to the aggregate
func (p *Product) addDomainEvent(event event.DomainEvent) {
	p.domainEvents = append(p.domainEvents, event)
}

// Business Rule: Name validation
func validateProductName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.NewInvalidProductNameError("name is required")
	}

	if len(name) < 3 {
		return errors.NewInvalidProductNameError("name must be at least 3 characters")
	}

	if len(name) > 255 {
		return errors.NewInvalidProductNameError("name cannot exceed 255 characters")
	}

	return nil
}

// Business Rule: Category validation
func validateCategory(category string) error {
	category = strings.TrimSpace(category)
	if category == "" {
		return errors.NewInvalidCategoryError("category is required")
	}

	// Business Rule: Only allow specific categories
	validCategories := []string{"coffee", "equipment", "accessories", "food", "drink"}
	if !contains(validCategories, strings.ToLower(category)) {
		return errors.NewInvalidCategoryError(category)
	}

	return nil
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

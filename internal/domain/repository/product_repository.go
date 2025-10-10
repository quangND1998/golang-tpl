package repository

import (
	"context"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
)

// ProductRepository defines operations for product persistence
// This is the interface (port) in Clean Architecture
type ProductRepository interface {
	// Command operations
	Create(ctx context.Context, product *model.Product) error
	Update(ctx context.Context, product *model.Product) error
	Delete(ctx context.Context, id string) error

	// Query operations
	FindByID(ctx context.Context, id string) (*model.Product, error)
	FindAll(ctx context.Context, filter ProductFilter) ([]*model.Product, error)
	FindByCategory(ctx context.Context, category string) ([]*model.Product, error)
	Count(ctx context.Context, filter ProductFilter) (int64, error)

	// Exists checks if product exists
	Exists(ctx context.Context, id string) (bool, error)
}

// ProductFilter represents query filter for products
type ProductFilter struct {
	Category string
	Status   model.ProductStatus
	MinPrice float64
	MaxPrice float64
	Search   string // Search in name or description
	Limit    int
	Offset   int
}

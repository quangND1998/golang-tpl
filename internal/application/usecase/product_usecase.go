package usecase

import (
	"context"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/dto"
)

// ProductCommandUseCase defines command operations (CUD)
type ProductCommandUseCase interface {
	CreateProduct(ctx context.Context, cmd dto.CreateProductCommand) (*dto.ProductResponse, error)
	UpdateProduct(ctx context.Context, cmd dto.UpdateProductCommand) (*dto.ProductResponse, error)
	DeleteProduct(ctx context.Context, cmd dto.DeleteProductCommand) error
	AddStock(ctx context.Context, cmd dto.AddStockCommand) error
}

// ProductQueryUseCase defines query operations (Read)
type ProductQueryUseCase interface {
	GetProduct(ctx context.Context, query dto.GetProductQuery) (*dto.ProductResponse, error)
	ListProducts(ctx context.Context, query dto.ListProductsQuery) (*dto.ProductListResponse, error)
}

// ProductUseCase combines command and query use cases
type ProductUseCase interface {
	ProductCommandUseCase
	ProductQueryUseCase
}

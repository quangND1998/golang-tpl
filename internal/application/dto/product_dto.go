package dto

import (
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
)

// Commands (Write operations)

// CreateProductCommand represents input for creating a product
type CreateProductCommand struct {
	Name        string
	Description string
	Price       float64
	Currency    string
	Category    string
	Stock       int
	UserID      string
}

// UpdateProductCommand represents input for updating a product
type UpdateProductCommand struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Currency    string
	Category    string
	Stock       int
	Status      model.ProductStatus
	UserID      string
}

// DeleteProductCommand represents input for deleting a product
type DeleteProductCommand struct {
	ID     string
	UserID string
}

// AddStockCommand represents input for adding stock
type AddStockCommand struct {
	ProductID  string
	Quantity   int
	SupplierID string
	UserID     string
}

// Queries (Read operations)

// GetProductQuery represents input for getting a product
type GetProductQuery struct {
	ID string
}

// ListProductsQuery represents input for listing products
type ListProductsQuery struct {
	Category string
	Status   model.ProductStatus
	MinPrice float64
	MaxPrice float64
	Search   string
	Limit    int
	Offset   int
}

// Response DTOs (Output)

// ProductResponse represents product response
type ProductResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Currency    string    `json:"currency"`
	Category    string    `json:"category"`
	Stock       int       `json:"stock"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductListResponse represents list of products response
type ProductListResponse struct {
	Products []*ProductResponse `json:"products"`
	Total    int64              `json:"total"`
	Limit    int                `json:"limit"`
	Offset   int                `json:"offset"`
}

// Mappers - Domain Model to DTO

// ToProductResponse converts domain model to response DTO
func ToProductResponse(p *model.Product) *ProductResponse {
	if p == nil {
		return nil
	}

	return &ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price.Amount,
		Currency:    p.Price.Currency,
		Category:    p.Category,
		Stock:       p.Stock,
		Status:      string(p.Status),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// ToProductListResponse converts domain models to list response DTO
func ToProductListResponse(products []*model.Product, total int64, limit, offset int) *ProductListResponse {
	responses := make([]*ProductResponse, 0, len(products))
	for _, p := range products {
		responses = append(responses, ToProductResponse(p))
	}

	return &ProductListResponse{
		Products: responses,
		Total:    total,
		Limit:    limit,
		Offset:   offset,
	}
}

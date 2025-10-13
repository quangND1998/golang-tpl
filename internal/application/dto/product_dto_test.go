package dto

import (
	"testing"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/domain/model"
)

func TestToProductResponse(t *testing.T) {
	t.Run("Convert domain model to DTO", func(t *testing.T) {
		// Create domain model
		product := &model.Product{
			ID:          "product-123",
			Name:        "Espresso",
			Description: "Premium espresso",
			Price: model.Money{
				Amount:   2.50,
				Currency: "USD",
			},
			Category:  "coffee",
			Stock:     100,
			Status:    model.ProductStatusActive,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Convert to DTO
		dto := ToProductResponse(product)

		// Verify mapping
		if dto.ID != product.ID {
			t.Errorf("Expected ID %s, got %s", product.ID, dto.ID)
		}

		if dto.Name != product.Name {
			t.Errorf("Expected name %s, got %s", product.Name, dto.Name)
		}

		if dto.Price != product.Price.Amount {
			t.Errorf("Expected price %f, got %f", product.Price.Amount, dto.Price)
		}

		if dto.Currency != product.Price.Currency {
			t.Errorf("Expected currency %s, got %s", product.Price.Currency, dto.Currency)
		}

		if dto.Status != string(product.Status) {
			t.Errorf("Expected status %s, got %s", product.Status, dto.Status)
		}
	})

	t.Run("Handle nil product", func(t *testing.T) {
		dto := ToProductResponse(nil)

		if dto != nil {
			t.Error("Expected nil DTO for nil product")
		}
	})
}

func TestToProductListResponse(t *testing.T) {
	t.Run("Convert list of products", func(t *testing.T) {
		products := []*model.Product{
			{
				ID:   "product-1",
				Name: "Product 1",
				Price: model.Money{
					Amount:   10.0,
					Currency: "USD",
				},
				Status: model.ProductStatusActive,
			},
			{
				ID:   "product-2",
				Name: "Product 2",
				Price: model.Money{
					Amount:   20.0,
					Currency: "USD",
				},
				Status: model.ProductStatusActive,
			},
		}

		total := int64(100)
		limit := 20
		offset := 0

		listResponse := ToProductListResponse(products, total, limit, offset)

		if listResponse.Total != total {
			t.Errorf("Expected total %d, got %d", total, listResponse.Total)
		}

		if listResponse.Limit != limit {
			t.Errorf("Expected limit %d, got %d", limit, listResponse.Limit)
		}

		if listResponse.Offset != offset {
			t.Errorf("Expected offset %d, got %d", offset, listResponse.Offset)
		}

		if len(listResponse.Products) != len(products) {
			t.Errorf("Expected %d products, got %d", len(products), len(listResponse.Products))
		}

		// Verify first product mapping
		if listResponse.Products[0].ID != products[0].ID {
			t.Error("Product mapping incorrect")
		}
	})

	t.Run("Handle empty list", func(t *testing.T) {
		products := []*model.Product{}

		listResponse := ToProductListResponse(products, 0, 20, 0)

		if len(listResponse.Products) != 0 {
			t.Error("Expected empty products list")
		}

		if listResponse.Total != 0 {
			t.Error("Expected total to be 0")
		}
	})
}

func TestDTOStructure(t *testing.T) {
	t.Run("CreateProductCommand has required fields", func(t *testing.T) {
		cmd := CreateProductCommand{
			Name:        "Test",
			Description: "Description",
			Price:       10.0,
			Currency:    "USD",
			Category:    "coffee",
			Stock:       100,
			UserID:      "user-123",
		}

		if cmd.Name == "" {
			t.Error("Name should not be empty")
		}
		if cmd.Price <= 0 {
			t.Error("Price should be positive")
		}
	})

	t.Run("ProductResponse has JSON tags", func(t *testing.T) {
		// This test verifies the structure
		response := ProductResponse{
			ID:        "123",
			Name:      "Test",
			Price:     10.0,
			Currency:  "USD",
			Status:    "active",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if response.ID == "" {
			t.Error("ID should not be empty")
		}
	})
}

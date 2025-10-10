package model

import (
	"testing"
)

func TestNewProduct(t *testing.T) {
	tests := []struct {
		name        string
		productName string
		description string
		category    string
		price       Money
		stock       int
		wantErr     bool
	}{
		{
			name:        "Valid product",
			productName: "Coffee Beans",
			description: "Premium coffee",
			category:    "coffee",
			price:       Money{Amount: 29.99, Currency: "USD"},
			stock:       100,
			wantErr:     false,
		},
		{
			name:        "Empty name",
			productName: "",
			description: "Description",
			category:    "coffee",
			price:       Money{Amount: 10, Currency: "USD"},
			stock:       10,
			wantErr:     true,
		},
		{
			name:        "Negative price",
			productName: "Product",
			description: "Description",
			category:    "coffee",
			price:       Money{Amount: -10, Currency: "USD"},
			stock:       10,
			wantErr:     true,
		},
		{
			name:        "Negative stock",
			productName: "Product",
			description: "Description",
			category:    "coffee",
			price:       Money{Amount: 10, Currency: "USD"},
			stock:       -10,
			wantErr:     true,
		},
		{
			name:        "Invalid category",
			productName: "Product",
			description: "Description",
			category:    "invalid",
			price:       Money{Amount: 10, Currency: "USD"},
			stock:       10,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct(tt.productName, tt.description, tt.category, tt.price, tt.stock)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewProduct() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("NewProduct() unexpected error: %v", err)
				return
			}

			if product.Name != tt.productName {
				t.Errorf("NewProduct() name = %v, want %v", product.Name, tt.productName)
			}

			if product.Status != ProductStatusActive {
				t.Errorf("NewProduct() status = %v, want %v", product.Status, ProductStatusActive)
			}

			if product.ID == "" {
				t.Errorf("NewProduct() ID should not be empty")
			}
		})
	}
}

func TestProduct_UpdatePrice(t *testing.T) {
	tests := []struct {
		name     string
		newPrice Money
		wantErr  bool
	}{
		{
			name:     "Valid price update",
			newPrice: Money{Amount: 20, Currency: "USD"},
			wantErr:  false,
		},
		{
			name:     "Negative price",
			newPrice: Money{Amount: -10, Currency: "USD"},
			wantErr:  true,
		},
		{
			name:     "Price reduction over 50%",
			newPrice: Money{Amount: 4, Currency: "USD"},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Tạo product mới cho mỗi test case để tránh side effects
			product, err := NewProduct("Test Product", "Description", "coffee", Money{Amount: 10, Currency: "USD"}, 10)
			if err != nil {
				t.Fatalf("Failed to create product: %v", err)
			}

			err = product.UpdatePrice(tt.newPrice)

			if tt.wantErr && err == nil {
				t.Errorf("UpdatePrice() expected error but got none")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("UpdatePrice() unexpected error: %v", err)
			}

			if !tt.wantErr && product.Price.Amount != tt.newPrice.Amount {
				t.Errorf("UpdatePrice() price = %v, want %v", product.Price.Amount, tt.newPrice.Amount)
			}
		})
	}
}

func TestProduct_ReduceStock(t *testing.T) {
	product, err := NewProduct("Test Product", "Description", "coffee", Money{Amount: 10, Currency: "USD"}, 100)
	if err != nil {
		t.Fatalf("Failed to create product: %v", err)
	}

	tests := []struct {
		name      string
		quantity  int
		wantStock int
		wantErr   bool
	}{
		{
			name:      "Valid reduction",
			quantity:  10,
			wantStock: 90,
			wantErr:   false,
		},
		{
			name:      "Insufficient stock",
			quantity:  200,
			wantStock: 90,
			wantErr:   true,
		},
		{
			name:      "Negative quantity",
			quantity:  -10,
			wantStock: 90,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialStock := product.Stock
			err := product.ReduceStock(tt.quantity)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ReduceStock() expected error but got none")
				}
				// Stock should not change on error
				if product.Stock != initialStock {
					t.Errorf("ReduceStock() stock changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("ReduceStock() unexpected error: %v", err)
			}

			if product.Stock != tt.wantStock {
				t.Errorf("ReduceStock() stock = %v, want %v", product.Stock, tt.wantStock)
			}
		})
	}
}

func TestProduct_IsAvailable(t *testing.T) {
	tests := []struct {
		name   string
		status ProductStatus
		stock  int
		want   bool
	}{
		{
			name:   "Active with stock",
			status: ProductStatusActive,
			stock:  10,
			want:   true,
		},
		{
			name:   "Active but no stock",
			status: ProductStatusActive,
			stock:  0,
			want:   false,
		},
		{
			name:   "Inactive with stock",
			status: ProductStatusInactive,
			stock:  10,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct("Test Product", "Description", "coffee", Money{Amount: 10, Currency: "USD"}, tt.stock)
			if err != nil {
				t.Fatalf("Failed to create product: %v", err)
			}
			product.Status = tt.status

			if got := product.IsAvailable(); got != tt.want {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.want)
			}
		})
	}
}

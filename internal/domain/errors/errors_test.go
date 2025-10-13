package errors

import (
	"errors"
	"testing"
)

func TestDomainError(t *testing.T) {
	t.Run("Create domain error", func(t *testing.T) {
		err := New(ErrCodeProductNotFound, "Product not found")

		if err.Code != ErrCodeProductNotFound {
			t.Errorf("Expected code %s, got %s", ErrCodeProductNotFound, err.Code)
		}

		if err.Message != "Product not found" {
			t.Errorf("Expected message 'Product not found', got %s", err.Message)
		}
	})

	t.Run("Error with details", func(t *testing.T) {
		err := NewInsufficientStockError(5, 10)

		if err.Code != ErrCodeInsufficientStock {
			t.Errorf("Expected code %s, got %s", ErrCodeInsufficientStock, err.Code)
		}

		available, ok := err.Details["available"]
		if !ok {
			t.Error("Expected 'available' in details")
		}
		if available != 5 {
			t.Errorf("Expected available=5, got %v", available)
		}

		requested, ok := err.Details["requested"]
		if !ok {
			t.Error("Expected 'requested' in details")
		}
		if requested != 10 {
			t.Errorf("Expected requested=10, got %v", requested)
		}
	})

	t.Run("Wrap error", func(t *testing.T) {
		originalErr := errors.New("database error")
		wrappedErr := Wrap(ErrCodeInternal, "Failed to save product", originalErr)

		if wrappedErr.Code != ErrCodeInternal {
			t.Errorf("Expected code %s, got %s", ErrCodeInternal, wrappedErr.Code)
		}

		if wrappedErr.Err != originalErr {
			t.Error("Expected wrapped error to contain original error")
		}

		// Test Unwrap
		if errors.Unwrap(wrappedErr) != originalErr {
			t.Error("Unwrap should return original error")
		}
	})

	t.Run("Error Is", func(t *testing.T) {
		err1 := New(ErrCodeProductNotFound, "Not found")
		err2 := New(ErrCodeProductNotFound, "Different message")
		err3 := New(ErrCodeInsufficientStock, "Different code")

		// Same error code
		if !errors.Is(err1, err2) {
			t.Error("Expected errors with same code to match")
		}

		// Different error code
		if errors.Is(err1, err3) {
			t.Error("Expected errors with different codes to not match")
		}
	})

	t.Run("Error string formatting", func(t *testing.T) {
		err := NewProductNotFoundError("product-123")
		errorStr := err.Error()

		if errorStr == "" {
			t.Error("Error string should not be empty")
		}

		// Should contain error code
		if err.Code == "" {
			t.Error("Error code should not be empty")
		}
	})

	t.Run("Add details fluently", func(t *testing.T) {
		err := New(ErrCodeInvalidPrice, "Invalid price").
			WithDetails("min", 0.0).
			WithDetails("max", 1000.0).
			WithDetails("provided", -10.0)

		if len(err.Details) != 3 {
			t.Errorf("Expected 3 details, got %d", len(err.Details))
		}
	})
}

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		name     string
		createFn func() *DomainError
		wantCode ErrorCode
	}{
		{
			name:     "ProductNotFoundError",
			createFn: func() *DomainError { return NewProductNotFoundError("123") },
			wantCode: ErrCodeProductNotFound,
		},
		{
			name:     "ProductAlreadyExistsError",
			createFn: func() *DomainError { return NewProductAlreadyExistsError("Espresso") },
			wantCode: ErrCodeProductAlreadyExists,
		},
		{
			name:     "InvalidProductNameError",
			createFn: func() *DomainError { return NewInvalidProductNameError("too short") },
			wantCode: ErrCodeInvalidProductName,
		},
		{
			name:     "InsufficientStockError",
			createFn: func() *DomainError { return NewInsufficientStockError(5, 10) },
			wantCode: ErrCodeInsufficientStock,
		},
		{
			name:     "InvalidCurrencyError",
			createFn: func() *DomainError { return NewInvalidCurrencyError("INVALID") },
			wantCode: ErrCodeInvalidCurrency,
		},
		{
			name:     "ProductDeletedError",
			createFn: func() *DomainError { return NewProductDeletedError() },
			wantCode: ErrCodeProductDeleted,
		},
		{
			name:     "ProductInactiveError",
			createFn: func() *DomainError { return NewProductInactiveError() },
			wantCode: ErrCodeProductInactive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.createFn()

			if err.Code != tt.wantCode {
				t.Errorf("Expected code %s, got %s", tt.wantCode, err.Code)
			}

			if err.Message == "" {
				t.Error("Error message should not be empty")
			}
		})
	}
}

func TestErrorAsType(t *testing.T) {
	t.Run("Can cast to DomainError", func(t *testing.T) {
		err := NewProductNotFoundError("123")

		var domainErr *DomainError
		if !errors.As(err, &domainErr) {
			t.Error("Should be able to cast to DomainError")
		}

		if domainErr.Code != ErrCodeProductNotFound {
			t.Error("Casted error should have correct code")
		}
	})

	t.Run("Regular error cannot cast", func(t *testing.T) {
		err := errors.New("regular error")

		var domainErr *DomainError
		if errors.As(err, &domainErr) {
			t.Error("Regular error should not cast to DomainError")
		}
	})
}

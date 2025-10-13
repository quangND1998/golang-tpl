package dto

import (
	"testing"
	"time"
)

func TestNewSuccessResponse(t *testing.T) {
	data := map[string]string{"message": "test"}

	response := NewSuccessResponse(data)

	if !response.Success {
		t.Error("Expected success to be true")
	}

	if response.Data == nil {
		t.Error("Expected data to not be nil")
	}

	if response.Error != nil {
		t.Error("Expected error to be nil")
	}

	if response.Metadata == nil {
		t.Error("Expected metadata to not be nil")
	}

	if response.Metadata.Version != "1.0" {
		t.Errorf("Expected version 1.0, got %s", response.Metadata.Version)
	}

	if response.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}
}

func TestNewErrorResponse(t *testing.T) {
	code := "VALIDATION_ERROR"
	message := "Invalid input"

	response := NewErrorResponse(code, message)

	if response.Success {
		t.Error("Expected success to be false")
	}

	if response.Data != nil {
		t.Error("Expected data to be nil")
	}

	if response.Code != code {
		t.Errorf("Expected code %s, got %s", code, response.Code)
	}

	if response.Message != message {
		t.Errorf("Expected message %s, got %s", message, response.Message)
	}
}

func TestNewErrorResponseWithDetails(t *testing.T) {
	code := "VALIDATION_ERROR"
	message := "Invalid input"
	details := map[string]interface{}{
		"field": "email",
		"value": "invalid-email",
	}

	response := NewErrorResponseWithDetails(code, message, details)

	if response.Error == nil {
		t.Fatal("Expected error to not be nil")
	}

	if response.Error.Details == nil {
		t.Fatal("Expected error details to not be nil")
	}

	if response.Error.Details["field"] != "email" {
		t.Error("Expected field detail to be 'email'")
	}
}

func TestWithRequestID(t *testing.T) {
	response := NewSuccessResponse("test")
	requestID := "req-123-456"

	response.WithRequestID(requestID)

	if response.Metadata.RequestID != requestID {
		t.Errorf("Expected request ID %s, got %s", requestID, response.Metadata.RequestID)
	}
}

func TestWithPagination(t *testing.T) {
	response := NewSuccessResponse("test")
	page := 1
	limit := 10
	totalItems := int64(45)

	response.WithPagination(page, limit, totalItems)

	if response.Metadata.Page == nil || *response.Metadata.Page != page {
		t.Errorf("Expected page %d", page)
	}

	if response.Metadata.Limit == nil || *response.Metadata.Limit != limit {
		t.Errorf("Expected limit %d", limit)
	}

	if response.Metadata.TotalItems == nil || *response.Metadata.TotalItems != totalItems {
		t.Errorf("Expected total items %d", totalItems)
	}

	expectedTotalPages := 5 // 45/10 = 4.5 -> 5
	if response.Metadata.TotalPages == nil || *response.Metadata.TotalPages != expectedTotalPages {
		t.Errorf("Expected total pages %d, got %d", expectedTotalPages, *response.Metadata.TotalPages)
	}
}

func TestWrapProduct(t *testing.T) {
	product := &ProductResponse{
		ID:        "123",
		Name:      "Test Product",
		Price:     10.0,
		Currency:  "USD",
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	response := WrapProduct(product)

	if !response.Success {
		t.Error("Expected success response")
	}

	data, ok := response.Data.(*ProductSuccessResponse)
	if !ok {
		t.Fatal("Expected data to be ProductSuccessResponse")
	}

	if data.Product.ID != product.ID {
		t.Error("Product ID mismatch")
	}
}

func TestWrapProductList(t *testing.T) {
	products := []*ProductResponse{
		{ID: "1", Name: "Product 1", Price: 10.0, Currency: "USD"},
		{ID: "2", Name: "Product 2", Price: 20.0, Currency: "USD"},
	}

	total := int64(2)
	page := 1
	limit := 10

	response := WrapProductList(products, total, page, limit)

	if !response.Success {
		t.Error("Expected success response")
	}

	data, ok := response.Data.(*ProductListSuccessResponse)
	if !ok {
		t.Fatal("Expected data to be ProductListSuccessResponse")
	}

	if len(data.Products) != len(products) {
		t.Errorf("Expected %d products, got %d", len(products), len(data.Products))
	}

	if data.Total != total {
		t.Errorf("Expected total %d, got %d", total, data.Total)
	}

	// Check pagination metadata
	if response.Metadata.Page == nil || *response.Metadata.Page != page {
		t.Error("Pagination metadata missing or incorrect")
	}
}

func TestResponseTimestamp(t *testing.T) {
	before := time.Now()
	response := NewSuccessResponse("test")
	after := time.Now()

	if response.Timestamp.Before(before) || response.Timestamp.After(after) {
		t.Error("Timestamp not within expected range")
	}
}

package dto

import (
	"time"
)

// APIResponse is the standard response wrapper for all API responses
type APIResponse struct {
	Success   bool          `json:"success"`
	Data      interface{}   `json:"data,omitempty"`
	Message   string        `json:"message"`
	Code      string        `json:"code"`
	Error     *ErrorDetails `json:"error,omitempty"` // Deprecated: use top-level message/code
	Metadata  *Metadata     `json:"metadata"`
	Timestamp time.Time     `json:"timestamp"`
}

// ErrorDetails contains additional error information (optional, for backward compatibility)
type ErrorDetails struct {
	Details map[string]interface{} `json:"details,omitempty"`
}

// ErrorInfo contains detailed error information (kept for backward compatibility)
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Metadata contains additional response metadata
type Metadata struct {
	RequestID  string `json:"request_id,omitempty"`
	Version    string `json:"version,omitempty"`
	Page       *int   `json:"page,omitempty"`
	Limit      *int   `json:"limit,omitempty"`
	TotalPages *int   `json:"total_pages,omitempty"`
	TotalItems *int64 `json:"total_items,omitempty"`
}

// NewSuccessResponse creates a successful API response
func NewSuccessResponse(data interface{}) *APIResponse {
	return &APIResponse{
		Success:   true,
		Data:      data,
		Message:   "success",
		Code:      "200",
		Error:     nil,
		Metadata:  &Metadata{Version: "1.0"},
		Timestamp: time.Now(),
	}
}

// NewSuccessResponseWithMessage creates a successful API response with custom message
func NewSuccessResponseWithMessage(data interface{}, message string) *APIResponse {
	return &APIResponse{
		Success:   true,
		Data:      data,
		Message:   message,
		Code:      "200",
		Error:     nil,
		Metadata:  &Metadata{Version: "1.0"},
		Timestamp: time.Now(),
	}
}

// NewSuccessResponseWithMetadata creates a successful API response with custom metadata
func NewSuccessResponseWithMetadata(data interface{}, metadata *Metadata) *APIResponse {
	if metadata.Version == "" {
		metadata.Version = "1.0"
	}

	return &APIResponse{
		Success:   true,
		Data:      data,
		Error:     nil,
		Metadata:  metadata,
		Timestamp: time.Now(),
	}
}

// NewErrorResponse creates an error API response
func NewErrorResponse(code, message string) *APIResponse {
	return &APIResponse{
		Success:   false,
		Data:      nil,
		Message:   message,
		Code:      code,
		Error:     nil, // Deprecated field
		Metadata:  &Metadata{Version: "1.0"},
		Timestamp: time.Now(),
	}
}

// NewErrorResponseWithDetails creates an error API response with details
func NewErrorResponseWithDetails(code, message string, details map[string]interface{}) *APIResponse {
	return &APIResponse{
		Success: false,
		Data:    nil,
		Message: message,
		Code:    code,
		Error: &ErrorDetails{
			Details: details,
		},
		Metadata:  &Metadata{Version: "1.0"},
		Timestamp: time.Now(),
	}
}

// WithRequestID adds request ID to the response
func (r *APIResponse) WithRequestID(requestID string) *APIResponse {
	if r.Metadata == nil {
		r.Metadata = &Metadata{}
	}
	r.Metadata.RequestID = requestID
	return r
}

// WithPagination adds pagination metadata to the response
func (r *APIResponse) WithPagination(page, limit int, totalItems int64) *APIResponse {
	if r.Metadata == nil {
		r.Metadata = &Metadata{}
	}

	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))

	r.Metadata.Page = &page
	r.Metadata.Limit = &limit
	r.Metadata.TotalPages = &totalPages
	r.Metadata.TotalItems = &totalItems

	return r
}

// ProductSuccessResponse wraps a single product response
type ProductSuccessResponse struct {
	Product *ProductResponse `json:"product"`
}

// ProductListSuccessResponse wraps a list of products response
type ProductListSuccessResponse struct {
	Products []*ProductResponse `json:"products"`
	Total    int64              `json:"total"`
}

// Helper functions for common responses

// WrapProduct wraps a single product in standard response
func WrapProduct(product *ProductResponse) *APIResponse {
	return NewSuccessResponse(&ProductSuccessResponse{
		Product: product,
	})
}

// WrapProductList wraps a list of products in standard response with pagination
func WrapProductList(products []*ProductResponse, total int64, page, limit int) *APIResponse {
	response := NewSuccessResponse(&ProductListSuccessResponse{
		Products: products,
		Total:    total,
	})

	if limit > 0 {
		response.WithPagination(page, limit, total)
	}

	return response
}

// WrapHealthCheck wraps health check response
func WrapHealthCheck(data interface{}) *APIResponse {
	return NewSuccessResponse(data)
}

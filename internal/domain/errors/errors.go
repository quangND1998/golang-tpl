package errors

import (
	"fmt"
)

// ErrorCode represents domain error codes
type ErrorCode string

const (
	// Product related errors
	ErrCodeProductNotFound      ErrorCode = "PRODUCT_NOT_FOUND"
	ErrCodeProductAlreadyExists ErrorCode = "PRODUCT_ALREADY_EXISTS"
	ErrCodeProductDeleted       ErrorCode = "PRODUCT_DELETED"
	ErrCodeProductInactive      ErrorCode = "PRODUCT_INACTIVE"

	// Validation errors
	ErrCodeInvalidProductName ErrorCode = "INVALID_PRODUCT_NAME"
	ErrCodeInvalidCategory    ErrorCode = "INVALID_CATEGORY"
	ErrCodeInvalidPrice       ErrorCode = "INVALID_PRICE"
	ErrCodeInvalidCurrency    ErrorCode = "INVALID_CURRENCY"
	ErrCodeInvalidQuantity    ErrorCode = "INVALID_QUANTITY"

	// Business rule violations
	ErrCodeInsufficientStock      ErrorCode = "INSUFFICIENT_STOCK"
	ErrCodeStockLimitExceeded     ErrorCode = "STOCK_LIMIT_EXCEEDED"
	ErrCodePriceReductionExceeded ErrorCode = "PRICE_REDUCTION_EXCEEDED"
	ErrCodePriceUnchanged         ErrorCode = "PRICE_UNCHANGED"
	ErrCodeCannotActivate         ErrorCode = "CANNOT_ACTIVATE"
	ErrCodeCannotDeactivate       ErrorCode = "CANNOT_DEACTIVATE"
	ErrCodeCannotDelete           ErrorCode = "CANNOT_DELETE"
	ErrCodeCannotPurchase         ErrorCode = "CANNOT_PURCHASE"
	ErrCodeQuantityLimitExceeded  ErrorCode = "QUANTITY_LIMIT_EXCEEDED"

	// Generic errors
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
	ErrCodeInvalidInput ErrorCode = "INVALID_INPUT"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeConflict     ErrorCode = "CONFLICT"
)

// DomainError represents a domain-level error
type DomainError struct {
	Code    ErrorCode
	Message string
	Details map[string]interface{}
	Err     error // wrapped error
}

// Error implements error interface
func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error
func (e *DomainError) Unwrap() error {
	return e.Err
}

// Is checks if error matches target error code
func (e *DomainError) Is(target error) bool {
	t, ok := target.(*DomainError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// WithDetails adds details to error
func (e *DomainError) WithDetails(key string, value interface{}) *DomainError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// New creates a new domain error
func New(code ErrorCode, message string) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// Wrap wraps an error with domain error
func Wrap(code ErrorCode, message string, err error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
		Details: make(map[string]interface{}),
	}
}

// Predefined errors for common cases

// Product not found errors
func NewProductNotFoundError(productID string) *DomainError {
	return New(ErrCodeProductNotFound, "Product not found").
		WithDetails("product_id", productID)
}

// Product already exists errors
func NewProductAlreadyExistsError(name string) *DomainError {
	return New(ErrCodeProductAlreadyExists, "Product with this name already exists").
		WithDetails("name", name)
}

// Validation errors
func NewInvalidProductNameError(reason string) *DomainError {
	return New(ErrCodeInvalidProductName, "Invalid product name: "+reason)
}

func NewInvalidCategoryError(category string) *DomainError {
	return New(ErrCodeInvalidCategory, "Invalid category").
		WithDetails("category", category)
}

func NewInvalidPriceError(reason string) *DomainError {
	return New(ErrCodeInvalidPrice, "Invalid price: "+reason)
}

func NewInvalidCurrencyError(currency string) *DomainError {
	return New(ErrCodeInvalidCurrency, "Unsupported currency").
		WithDetails("currency", currency)
}

func NewInvalidQuantityError(reason string) *DomainError {
	return New(ErrCodeInvalidQuantity, "Invalid quantity: "+reason)
}

// Business rule errors
func NewInsufficientStockError(available, requested int) *DomainError {
	return New(ErrCodeInsufficientStock, "Insufficient stock").
		WithDetails("available", available).
		WithDetails("requested", requested)
}

func NewStockLimitExceededError(limit, requested int) *DomainError {
	return New(ErrCodeStockLimitExceeded, "Stock limit exceeded").
		WithDetails("limit", limit).
		WithDetails("requested", requested)
}

func NewPriceReductionExceededError(maxReduction float64) *DomainError {
	return New(ErrCodePriceReductionExceeded, "Price reduction exceeds maximum allowed").
		WithDetails("max_reduction_percent", maxReduction*100)
}

func NewPriceUnchangedError() *DomainError {
	return New(ErrCodePriceUnchanged, "New price must be different from current price")
}

func NewCannotActivateError(reason string) *DomainError {
	return New(ErrCodeCannotActivate, "Cannot activate product: "+reason)
}

func NewCannotDeactivateError(reason string) *DomainError {
	return New(ErrCodeCannotDeactivate, "Cannot deactivate product: "+reason)
}

func NewCannotDeleteError(reason string) *DomainError {
	return New(ErrCodeCannotDelete, "Cannot delete product: "+reason)
}

func NewCannotPurchaseError(reason string) *DomainError {
	return New(ErrCodeCannotPurchase, "Cannot purchase product: "+reason)
}

func NewQuantityLimitExceededError(limit, requested int) *DomainError {
	return New(ErrCodeQuantityLimitExceeded, "Quantity limit exceeded").
		WithDetails("limit", limit).
		WithDetails("requested", requested)
}

// Product deleted error
func NewProductDeletedError() *DomainError {
	return New(ErrCodeProductDeleted, "Cannot perform operation on deleted product")
}

// Product inactive error
func NewProductInactiveError() *DomainError {
	return New(ErrCodeProductInactive, "Product is not active")
}

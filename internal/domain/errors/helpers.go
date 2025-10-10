package errors

// NewInvalidInputError creates a generic invalid input error
func NewInvalidInputError(message string) *DomainError {
	return New(ErrCodeInvalidInput, message)
}

// NewInternalError creates an internal error
func NewInternalError(message string, err error) *DomainError {
	return Wrap(ErrCodeInternal, message, err)
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError() *DomainError {
	return New(ErrCodeUnauthorized, "Unauthorized access")
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(resource string) *DomainError {
	return New(ErrCodeForbidden, "Access forbidden").
		WithDetails("resource", resource)
}

// NewConflictError creates a conflict error
func NewConflictError(message string) *DomainError {
	return New(ErrCodeConflict, message)
}

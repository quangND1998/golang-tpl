package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// ErrorHandler handles errors and provides appropriate responses
type ErrorHandler struct {
	logger *logger.Logger
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error     string            `json:"error"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Details   map[string]string `json:"details,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	RequestID string            `json:"request_id,omitempty"`
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(logger *logger.Logger) *ErrorHandler {
	return &ErrorHandler{
		logger: logger,
	}
}

// HandleGRPCError handles gRPC errors and converts them to HTTP responses
func (eh *ErrorHandler) HandleGRPCError(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	// Extract request ID from context
	requestID := eh.getRequestID(ctx)

	// Log the error
	eh.logger.Error("gRPC error occurred",
		"error", err,
		"request_id", requestID,
		"method", r.Method,
		"path", r.URL.Path)

	// Convert gRPC error to HTTP response
	httpStatus, errorResponse := eh.convertGRPCErrorToHTTP(err, requestID)

	// Set headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)

	// Write response
	w.WriteHeader(httpStatus)

	// Marshal and write error response
	if err := marshaler.NewEncoder(w).Encode(errorResponse); err != nil {
		eh.logger.Error("Failed to marshal error response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// convertGRPCErrorToHTTP converts gRPC errors to HTTP status codes and responses
func (eh *ErrorHandler) convertGRPCErrorToHTTP(err error, requestID string) (int, *ErrorResponse) {
	// Check if it's a gRPC status error
	if st, ok := status.FromError(err); ok {
		code := st.Code()
		message := st.Message()

		switch code {
		case codes.OK:
			return http.StatusOK, &ErrorResponse{
				Error:     "success",
				Code:      "OK",
				Message:   "Request successful",
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.InvalidArgument:
			return http.StatusBadRequest, &ErrorResponse{
				Error:     "invalid_argument",
				Code:      "INVALID_ARGUMENT",
				Message:   message,
				Details:   map[string]string{"field": "request"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.Unauthenticated:
			return http.StatusUnauthorized, &ErrorResponse{
				Error:     "unauthenticated",
				Code:      "UNAUTHENTICATED",
				Message:   "Authentication required",
				Details:   map[string]string{"reason": "missing_or_invalid_token"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.PermissionDenied:
			return http.StatusForbidden, &ErrorResponse{
				Error:     "permission_denied",
				Code:      "PERMISSION_DENIED",
				Message:   "Insufficient permissions",
				Details:   map[string]string{"reason": "access_denied"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.NotFound:
			return http.StatusNotFound, &ErrorResponse{
				Error:     "not_found",
				Code:      "NOT_FOUND",
				Message:   "Resource not found",
				Details:   map[string]string{"resource": "requested_resource"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.AlreadyExists:
			return http.StatusConflict, &ErrorResponse{
				Error:     "already_exists",
				Code:      "ALREADY_EXISTS",
				Message:   "Resource already exists",
				Details:   map[string]string{"resource": "duplicate_resource"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.ResourceExhausted:
			return http.StatusTooManyRequests, &ErrorResponse{
				Error:     "resource_exhausted",
				Code:      "RESOURCE_EXHAUSTED",
				Message:   "Resource exhausted",
				Details:   map[string]string{"reason": "resource_exhausted"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.FailedPrecondition:
			return http.StatusPreconditionFailed, &ErrorResponse{
				Error:     "failed_precondition",
				Code:      "FAILED_PRECONDITION",
				Message:   "Precondition failed",
				Details:   map[string]string{"reason": "precondition_not_met"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.Aborted:
			return http.StatusConflict, &ErrorResponse{
				Error:     "aborted",
				Code:      "ABORTED",
				Message:   "Operation aborted",
				Details:   map[string]string{"reason": "operation_aborted"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.OutOfRange:
			return http.StatusBadRequest, &ErrorResponse{
				Error:     "out_of_range",
				Code:      "OUT_OF_RANGE",
				Message:   "Value out of range",
				Details:   map[string]string{"reason": "invalid_range"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.Unimplemented:
			return http.StatusNotImplemented, &ErrorResponse{
				Error:     "unimplemented",
				Code:      "UNIMPLEMENTED",
				Message:   "Method not implemented",
				Details:   map[string]string{"method": "requested_method"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.Internal:
			return http.StatusInternalServerError, &ErrorResponse{
				Error:     "internal",
				Code:      "INTERNAL",
				Message:   "Internal server error",
				Details:   map[string]string{"reason": "server_error"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.Unavailable:
			return http.StatusServiceUnavailable, &ErrorResponse{
				Error:     "unavailable",
				Code:      "UNAVAILABLE",
				Message:   "Service temporarily unavailable",
				Details:   map[string]string{"reason": "service_down"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		case codes.DeadlineExceeded:
			return http.StatusGatewayTimeout, &ErrorResponse{
				Error:     "deadline_exceeded",
				Code:      "DEADLINE_EXCEEDED",
				Message:   "Request timeout",
				Details:   map[string]string{"reason": "timeout"},
				Timestamp: time.Now(),
				RequestID: requestID,
			}

		default:
			return http.StatusInternalServerError, &ErrorResponse{
				Error:     "unknown",
				Code:      "UNKNOWN",
				Message:   "Unknown error occurred",
				Details:   map[string]string{"grpc_code": code.String()},
				Timestamp: time.Now(),
				RequestID: requestID,
			}
		}
	}

	// Handle non-gRPC errors
	return http.StatusInternalServerError, &ErrorResponse{
		Error:     "internal",
		Code:      "INTERNAL",
		Message:   "Internal server error",
		Details:   map[string]string{"reason": "unknown_error"},
		Timestamp: time.Now(),
		RequestID: requestID,
	}
}

// HandleHTTPError handles HTTP errors and provides appropriate responses
func (eh *ErrorHandler) HandleHTTPError(c *gin.Context, err error, statusCode int) {
	requestID := eh.getRequestIDFromGin(c)

	// Log the error
	eh.logger.Error("HTTP error occurred",
		"error", err,
		"request_id", requestID,
		"status_code", statusCode,
		"method", c.Request.Method,
		"path", c.Request.URL.Path)

	// Create error response
	errorResponse := &ErrorResponse{
		Error:     http.StatusText(statusCode),
		Code:      fmt.Sprintf("HTTP_%d", statusCode),
		Message:   err.Error(),
		Timestamp: time.Now(),
		RequestID: requestID,
	}

	// Set headers
	c.Header("X-Request-ID", requestID)

	// Return JSON response
	c.JSON(statusCode, errorResponse)
}

// getRequestID extracts request ID from context
func (eh *ErrorHandler) getRequestID(ctx context.Context) string {
	if requestID := ctx.Value("request_id"); requestID != nil {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// getRequestIDFromGin extracts request ID from Gin context
func (eh *ErrorHandler) getRequestIDFromGin(c *gin.Context) string {
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		return requestID
	}
	return ""
}

// CreateCustomErrorHandler creates a custom error handler for gRPC Gateway
func CreateCustomErrorHandler(logger *logger.Logger) runtime.ErrorHandlerFunc {
	errorHandler := NewErrorHandler(logger)
	return errorHandler.HandleGRPCError
}

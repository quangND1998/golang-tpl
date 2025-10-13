package middleware

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// RecoveryMiddleware provides panic recovery for HTTP requests
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Get request ID from context
		requestID, _ := c.Get("request_id")

		// Get stack trace
		stack := make([]byte, 4096)
		length := runtime.Stack(stack, false)

		// Log the panic
		logger := logger.New(logger.Config{
			Level:     "info",
			Format:    "json",
			AddSource: true,
		})

		logger.Error("Panic recovered",
			"request_id", requestID,
			"panic", recovered,
			"stack", string(stack[:length]),
			"path", c.Request.URL.Path,
			"method", c.Request.Method,
		)

		// Return error response
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":      "Internal server error",
			"request_id": requestID,
		})
	})
}

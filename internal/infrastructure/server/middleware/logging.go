package middleware

import (
	"github.com/gin-gonic/gin"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// LoggerMiddleware provides structured logging for HTTP requests
func LoggerMiddleware(log *logger.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Get request ID from context
		requestID, _ := param.Keys["request_id"].(string)

		// Log structured request
		log.Info("HTTP Request",
			"request_id", requestID,
			"method", param.Method,
			"path", param.Path,
			"status", param.StatusCode,
			"latency", param.Latency,
			"client_ip", param.ClientIP,
			"user_agent", param.Request.UserAgent(),
		)

		return ""
	})
}

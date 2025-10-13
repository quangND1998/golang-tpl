package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// APIAuthMiddleware provides API key authentication for partner clients
func APIAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get API key from header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key required",
			})
			c.Abort()
			return
		}

		// Validate API key (this should be implemented with proper validation)
		if !isValidAPIKey(apiKey) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}

		// Set partner info in context
		c.Set("partner_id", extractPartnerID(apiKey))
		c.Next()
	}
}

// JWTAuthMiddleware provides JWT authentication for public clients
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization format",
			})
			c.Abort()
			return
		}

		token := tokenParts[1]

		// Validate JWT token (this should be implemented with proper JWT validation)
		if !isValidJWT(token) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
			})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", extractUserID(token))
		c.Next()
	}
}

// isValidAPIKey validates the API key
func isValidAPIKey(apiKey string) bool {
	// TODO: Implement proper API key validation
	// This should check against a database or cache
	return len(apiKey) > 0
}

// extractPartnerID extracts partner ID from API key
func extractPartnerID(apiKey string) string {
	// TODO: Implement proper partner ID extraction
	// This should decode the API key to get partner information
	return "partner_" + apiKey[:8]
}

// isValidJWT validates the JWT token
func isValidJWT(token string) bool {
	// TODO: Implement proper JWT validation
	// This should verify the token signature and expiration
	return len(token) > 0
}

// extractUserID extracts user ID from JWT token
func extractUserID(token string) string {
	// TODO: Implement proper user ID extraction from JWT
	// This should decode the JWT payload to get user information
	return "user_" + token[:8]
}

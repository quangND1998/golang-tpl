package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RequestIDGenerator interface {
	Generate() string
}
type UUIDv7Generator struct {
	prefix string
}

func NewUUIDv7Generator(prefix string) *UUIDv7Generator {
	if prefix == "" {
		prefix = "req"
	}
	return &UUIDv7Generator{prefix: prefix}
}

// Generate creates a new UUID v7 based request ID (time-ordered)
// Format: req-018e7f91-8c61-7000-8000-000000000000
func (g *UUIDv7Generator) Generate() string {
	id, err := uuid.NewV7()
	if err != nil {
		// Fallback to v4 if v7 fails
		id = uuid.New()
	}
	return fmt.Sprintf("%s-%s", g.prefix, id.String())
}

var defaultGenerator RequestIDGenerator = NewUUIDv7Generator("req")

func generateRequestID() string {
	return defaultGenerator.Generate()
}

// RequestIDMiddleware creates a Gin middleware for request ID handling
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Set("X-Request-ID", requestID)
		c.Next()
	}
}

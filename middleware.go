package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// ============ Custom Middleware ============

// requestValidationMiddleware validates all incoming requests
func requestValidationMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Check if Content-Type is application/json for POST, PUT requests
		if c.Request().Method == "POST" || c.Request().Method == "PUT" {
			contentType := c.Request().Header.Get("Content-Type")
			if contentType != "" && !strings.Contains(contentType, "application/json") {
				return c.JSON(400, ErrorResponse{
					Code: "INVALID_CONTENT_TYPE",
					Message: "Content-Type must be application/json",
				})
			}
		}

		// Add request start time to context
		c.Set("start_time", time.Now())

		return next(c)
	}
}

// LoggingMiddleware logs all requests with timing
func LoggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		startTime := time.Now()
		requestID := c.Request().Header.Get("X-Request-ID")

		// Log request
		log.Printf("[%s] %s %s %s", requestID, c.Request().Method, c.Request().URL.Path, c.Request().RemoteAddr)

		// Execute handler
		err := next(c)

		// Log response
		duration := time.Since(startTime)
		statusCode := c.Response().Status
		log.Printf("[%s] %d %s - %v", requestID, statusCode, c.Request().URL.Path, duration)

		return err
	}
}

// AuthMiddleware validates authentication (implement as needed)
func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Example: Check for Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(401, ErrorResponse{
				Code: "UNAUTHORIZED",
				Message: "Missing Authorization header",
			})
		}

		// Validate token (implement your logic)
		if !validateToken(authHeader) {
			return c.JSON(401, ErrorResponse{
				Code: "INVALID_TOKEN",
				Message: "Invalid or expired token",
			})
		}

		return next(c)
	}
}

// RateLimitMiddleware limits requests per IP (simple implementation)
func RateLimitMiddleware(requestsPerMinute int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Implement rate limiting logic here
			// This is a simplified example
			clientIP := c.RealIP()
			_ = clientIP // Use this to track requests per IP

			return next(c)
		}
	}
}

// ============ Helper Functions ============

// validateToken validates JWT or other authentication tokens
func validateToken(token string) bool {
	// Implement your token validation logic
	// This is a placeholder
	return len(token) > 0
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// getCurrentTimestamp returns the current timestamp in ISO 8601 format
func getCurrentTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// sanitizeString sanitizes user input to prevent injection attacks
func sanitizeString(input string) string {
	// Trim whitespace
	input = strings.TrimSpace(input)

	// Remove potentially harmful characters if needed
	// This is a basic implementation - enhance as needed

	return input
}

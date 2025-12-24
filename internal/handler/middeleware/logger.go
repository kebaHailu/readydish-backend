package middleware

import (
	"bytes"
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

type Logger interface {
	Info(msg string)
	Error(msg string)
	Infof(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func RequestLogger(logger Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Read request body
		var requestBody string
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Capture response body
		responseBody := &bytes.Buffer{}
		writer := &responseBodyWriter{body: responseBody, ResponseWriter: c.Writer}
		c.Writer = writer

		// Get user info if available (before processing)
		userID := c.GetString("userID")
		userEmail := c.GetString("userEmail")
		userRole := c.GetString("userRole")

		// Log request
		if requestBody != "" && len(requestBody) < 1000 { // Only log if body is not too large
			logger.Infof("Request: %s %s | IP: %s | User-Agent: %s | UserID: %s | Email: %s | Role: %s | Body: %s",
				c.Request.Method,
				path,
				c.ClientIP(),
				c.Request.UserAgent(),
				userID,
				userEmail,
				userRole,
				requestBody,
			)
		} else {
			logger.Infof("Request: %s %s | IP: %s | User-Agent: %s | UserID: %s | Email: %s | Role: %s",
				c.Request.Method,
				path,
				c.ClientIP(),
				c.Request.UserAgent(),
				userID,
				userEmail,
				userRole,
			)
		}

		if raw != "" {
			path = path + "?" + raw
		}

		// Process request
		c.Next()

		// Calculate request duration
		latency := time.Since(start)

		// Get response status
		statusCode := c.Writer.Status()

		// Get response body
		responseBodyStr := responseBody.String()
		if len(responseBodyStr) > 1000 {
			responseBodyStr = responseBodyStr[:1000] + "... (truncated)"
		}

		// Log response
		if statusCode >= 400 {
			if responseBodyStr != "" {
				logger.Errorf("Response: %s %s | Status: %d | Latency: %v | IP: %s | UserID: %s | Email: %s | Role: %s | Body: %s",
					c.Request.Method,
					path,
					statusCode,
					latency,
					c.ClientIP(),
					userID,
					userEmail,
					userRole,
					responseBodyStr,
				)
			} else {
				logger.Errorf("Response: %s %s | Status: %d | Latency: %v | IP: %s | UserID: %s | Email: %s | Role: %s",
					c.Request.Method,
					path,
					statusCode,
					latency,
					c.ClientIP(),
					userID,
					userEmail,
					userRole,
				)
			}
		} else {
			if responseBodyStr != "" && len(responseBodyStr) < 500 {
				logger.Infof("Response: %s %s | Status: %d | Latency: %v | IP: %s | UserID: %s | Email: %s | Role: %s | Body: %s",
					c.Request.Method,
					path,
					statusCode,
					latency,
					c.ClientIP(),
					userID,
					userEmail,
					userRole,
					responseBodyStr,
				)
			} else {
				logger.Infof("Response: %s %s | Status: %d | Latency: %v | IP: %s | UserID: %s | Email: %s | Role: %s",
					c.Request.Method,
					path,
					statusCode,
					latency,
					c.ClientIP(),
					userID,
					userEmail,
					userRole,
				)
			}
		}
	}
}

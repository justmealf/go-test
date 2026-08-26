package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// CORSProtection mengatur izin Cross-Origin Resource Sharing
func CORSProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientOrigin := os.Getenv("FRONTEND_URL")
		if clientOrigin == "" {
			clientOrigin = "http://localhost:3000" // Default alamat frontend Vue
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", clientOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true") // Wajib true untuk kirim/terima Cookie
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-XSRF-TOKEN")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		// Handle HTTP Preflight Request (OPTIONS)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

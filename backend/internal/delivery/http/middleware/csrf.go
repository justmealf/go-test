package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateRandomToken() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func CSRFProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Pasang CSRF token jika belum ada
		csrfCookie, err := c.Cookie("XSRF-TOKEN")
		if err != nil || csrfCookie == "" {
			csrfCookie = generateRandomToken()
			http.SetCookie(c.Writer, &http.Cookie{
				Name:     "XSRF-TOKEN",
				Value:    csrfCookie,
				Path:     "/",
				HttpOnly: false, // Dibaca oleh Axios Interceptor
				SameSite: http.SameSiteLaxMode,
			})
		}

		// Validasi untuk method yang mengubah data (POST, PUT, PATCH, DELETE)
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" || c.Request.Method == "DELETE" {
			headerToken := c.GetHeader("X-XSRF-TOKEN")
			if headerToken == "" || headerToken != csrfCookie {
				c.JSON(http.StatusForbidden, gin.H{
					"success": false,
					"message": "Invalid CSRF token",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

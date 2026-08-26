package middleware

import (
	"net/http"

	"helpdesk-backend/internal/pkg/auth"

	"github.com/gin-gonic/gin"
)

// Authenticate mengecek validitas HttpOnly Cookie
func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("access_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Authentication required. Cookie missing.",
			})
			c.Abort()
			return
		}

		claims, err := auth.ValidateToken(cookie)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Invalid or expired session token.",
			})
			c.Abort()
			return
		}

		// Simpan context untuk request downstream
		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// AuthorizeRole membatasi akses berdasarkan RBAC
func AuthorizeRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Access denied"})
			c.Abort()
			return
		}

		userRole := role.(string)
		for _, allowed := range allowedRoles {
			if userRole == allowed {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "You do not have permission to access this resource",
		})
		c.Abort()
	}
}

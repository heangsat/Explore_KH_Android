package middleware

import (
	"net/http"
	"strings"

	backendauth "github.com/explorekh/backend/internal/auth"
	"github.com/explorekh/backend/internal/config"
	"github.com/gin-gonic/gin"
)

const UserContextKey = "authUser"

func RequireAuth(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondAuthError(c, http.StatusUnauthorized, "unauthorized", "Authentication is required.")
			return
		}

		claims, err := backendauth.ValidateAccessToken(cfg.JWTSecret, cfg.JWTIssuer, parts[1])
		if err != nil {
			respondAuthError(c, http.StatusUnauthorized, "unauthorized", "Invalid or expired access token.")
			return
		}

		c.Set(UserContextKey, claims)
		c.Next()
	}
}

func AuthClaims(c *gin.Context) (*backendauth.Claims, bool) {
	value, exists := c.Get(UserContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := value.(*backendauth.Claims)
	return claims, ok
}

func respondAuthError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{"code": code, "message": message},
	})
}

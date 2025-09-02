package middleware

import (
	"net/http"
	"strings"

	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

var JwtKey = []byte("your-secret-key") // same as controllers

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "Missing authorization header"})
			c.Abort()
			return
		}

		// Extract token
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "Invalid authorization format"})
			c.Abort()
			return
		}

		// Parse token
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return JwtKey, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Load user from DB
		var user models.User
		if err := database.DB.First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "User not found"})
			c.Abort()
			return
		}

		// 🔑 Blacklist check: compare provided token with DB stored token
		// if user.Token == "" || user.Token != tokenStr {
		// 	c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "Token is blacklisted or invalid"})
		// 	c.Abort()
		// 	return
		// }

		// Save user in context
		c.Set("user", user)
		c.Next()
	}
}

// AdminOnly ensures only admins can access certain routes
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userData, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true, "message": "Unauthorized"})
			c.Abort()
			return
		}

		user := userData.(models.User)
		if !user.IsAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": true, "message": "Admins only"})
			c.Abort()
			return
		}

		c.Next()
	}
}

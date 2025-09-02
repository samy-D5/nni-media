package controller

import (
	"fmt"
	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"
	"jwt-auth/internal/helpers"
	"jwt-auth/internal/middleware"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("your-secret-key") // keep this secure

// JWT Claims struct
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
	jwt.StandardClaims
}

func Login(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "Invalid payload",
			"data":    nil,
			"token":   nil,
		})
		return
	}

	// ✅ 1. Hardcoded Admin Login (for first-time bootstrap)
	if input.Username == "admin" && input.Password == "admin123" {
		expirationTime := time.Now().Add(24 * time.Hour)
		claims := &Claims{
			UserID:   1,
			Username: "admin",
			IsAdmin:  true,
			StandardClaims: jwt.StandardClaims{
				ExpiresAt: expirationTime.Unix(),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString(jwtKey)

		// 🔑 Save token in DB
		adminToken := models.Token{
			UserID:        1,
			Token:         tokenString,
			ExpiresAt:     expirationTime,
			IsBlacklisted: false,
		}
		database.DB.Create(&adminToken)

		c.JSON(http.StatusOK, gin.H{
			"error":   false,
			"message": "success",
			"data": gin.H{
				"id":       1,
				"username": "admin",
				"is_admin": true,
			},
			"token": tokenString,
		})
		return
	}

	// ✅ 2. Check DB user
	var user models.User
	if err := database.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "Invalid username or password",
			"data":    nil,
			"token":   nil,
		})
		return
	}

	// Debug: Print stored hash and input password
	fmt.Printf("Stored hash: %s\n", user.Password)
	fmt.Printf("Input password: %s\n", input.Password)
	fmt.Printf("Hash length: %d\n", len(user.Password))

	// ✅ 3. Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "Invalid username or password...",
			"data":    nil,
			"token":   nil,
		})
		return
	}

	// ✅ 4. Generate JWT
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		IsAdmin:  user.IsAdmin,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Token generation failed",
			"data":    nil,
			"token":   nil,
		})
		return
	}

	// ✅ Store token in DB
	newToken := models.Token{
		UserID:        user.ID,
		Token:         tokenString,
		ExpiresAt:     expirationTime,
		IsBlacklisted: false,
	}

	if err := database.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to store token",
			"data":    nil,
			"token":   nil,
		})
		return
	}

	// Hide password before sending
	user.Password = ""

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Login successful",
		"data":    user,
		"token":   tokenString,
	})
}

func Refresh(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "Unauthorized",
			"data":    nil,
			"token":   nil,
		})
		return
	}
	u := user.(models.User)

	expirationTime := time.Now().Add(15 * time.Minute)
	claims := &middleware.Claims{
		UserID:   u.ID,
		Username: u.Username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(middleware.JwtKey)

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "success",
		"data":    u,
		"token":   tokenString,
		"exp_at":  expirationTime.Format(time.RFC3339),
	})
}

func Logout(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "Unauthorized",
			"data":    nil,
		})
		return
	}
	u := user.(models.User)

	// Overwrite password with random string (invalidate old password)
	randomPwd := helpers.GenerateRandomString(32)
	hashed, err := bcrypt.GenerateFromPassword([]byte(randomPwd), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Logout failed...",
			"data":    nil,
		})
		return
	}

	if err := database.DB.Model(&u).Update("password", string(hashed)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Logout failed",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Logged out successfully",
		"data":    u,
	})
}

package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
)

func CreateUser(c *gin.Context) {
	var input struct {
		Username  string `json:"username" binding:"required"`
		Password  string `json:"password" binding:"required"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Mobile    string `json:"mobile"`
		IsActive  bool   `json:"is_active"`
		Cities    []uint `json:"cities" binding:"required"` // ✅ Must provide cities

	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if len(input.Cities) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "At least one city must be assigned",
			"data":    nil,
		})
		return
	}

	// Check if username already exists
	var existingUser models.User
	if err := database.DB.Where("username = ?", input.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error":   true,
			"message": "Username already exists",
			"data":    nil,
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to hash password",
			"data":    nil,
		})
		return
	}

	// Check if an admin already exists
	var adminCount int64
	if err := database.DB.Model(&models.User{}).Where("is_admin = ?", true).Count(&adminCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "DB error",
			"data":    nil,
		})
		return
	}

	// Convert []string to JSON
	citiesJSON, _ := json.Marshal(input.Cities)

	user := models.User{
		Username:  input.Username,
		Password:  string(hashedPassword), // Store as string
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Mobile:    input.Mobile,
		IsActive:  input.IsActive,
		IsAdmin:   adminCount == 0, // First user becomes admin
		Cities:    datatypes.JSON(citiesJSON),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	user.Password = ""
	//c.JSON(http.StatusCreated, user)
	c.JSON(http.StatusCreated, gin.H{
		"error":   false,
		"message": "success",
		"data":    user,
	})
}

// Get all users
func GetUsers(c *gin.Context) {
	var users []models.User
	if err := database.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	for i := range users {
		users[i].Password = ""
	}
	//c.JSON(http.StatusOK, users)
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "success",
		"data":    users,
	})
}

// Get user by ID
func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "User not found",
			"data":    nil,
		})
		return
	}
	user.Password = ""
	//c.JSON(http.StatusOK, user)
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "success",
		"data":    user,
	})
}

// Update user
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "User not found",
			"data":    nil,
		})
		return
	}

	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if input.Password != "" {
		// Use bcrypt directly instead of calling hashPassword
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   true,
				"message": "Failed to hash password",
				"data":    nil,
			})
			return
		}
		user.Password = string(hashed)
	}
	if input.Username != "" {
		user.Username = input.Username
	}
	if input.FirstName != "" {
		user.FirstName = input.FirstName
	}
	if input.LastName != "" {
		user.LastName = input.LastName
	}
	if input.Mobile != "" {
		user.Mobile = input.Mobile
	}
	user.IsActive = input.IsActive
	// user.IsAdmin = input.IsAdmin // prevent privilege escalation

	user.UpdatedAt = time.Now()

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	user.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "success",
		"data":    user,
	})
}

// Delete user
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	parsedID, _ := strconv.Atoi(id)

	if err := database.DB.Delete(&models.User{}, parsedID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "User deleted successfully",
		"data":    nil,
	})
}

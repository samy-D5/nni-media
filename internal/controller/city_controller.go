package controller

import (
	"net/http"

	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"

	"github.com/gin-gonic/gin"
)

// Get all cities
func GetCities(c *gin.Context) {
	var cities []models.City
	if err := database.DB.Find(&cities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Cities fetched successfully",
		"data":    cities,
	})
}

// Create city
func CreateCity(c *gin.Context) {
	var city models.City
	if err := c.ShouldBindJSON(&city); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	if err := database.DB.Create(&city).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"error":   false,
		"message": "City created successfully",
		"data":    city,
	})
}

// Get city by ID
func GetCity(c *gin.Context) {
	id := c.Param("id")
	var city models.City
	if err := database.DB.First(&city, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "City not found",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "City fetched successfully",
		"data":    city,
	})
}

// Update city
func UpdateCity(c *gin.Context) {
	id := c.Param("id")
	var city models.City
	if err := database.DB.First(&city, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "City not found",
			"data":    nil,
		})
		return
	}

	if err := c.ShouldBindJSON(&city); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if err := database.DB.Save(&city).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "City updated successfully",
		"data":    city,
	})
}

// Delete city
func DeleteCity(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.City{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "City deleted successfully",
		"data":    nil,
	})
}

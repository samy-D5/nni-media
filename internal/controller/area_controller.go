package controller

import (
	"net/http"
	"strconv"
	"time"

	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"

	"github.com/gin-gonic/gin"
)

type AreaWithCity struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	CityID    uint      `json:"city_id"`
	CityName  string    `json:"city_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Get all areas
func GetAreas(c *gin.Context) {
	var areas []AreaWithCity

	if err := database.DB.Table("areas").
		Select("areas.id as id, areas.name as name, areas.city_id, cities.name as city_name, areas.created_at, areas.updated_at").
		Joins("JOIN cities ON areas.city_id = cities.id").
		Scan(&areas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Areas fetched successfully",
		"data":    areas,
	})
}

// Create area
func CreateArea(c *gin.Context) {
	var area models.Area
	if err := c.ShouldBindJSON(&area); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if err := database.DB.Create(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	// Return area with city info using JOIN
	var result AreaWithCity
	if err := database.DB.Table("areas").
		Select("areas.id as id, areas.name as name, areas.city_id, cities.name as city_name, areas.created_at, areas.updated_at").
		Joins("JOIN cities ON areas.city_id = cities.id").
		Where("areas.id = ?", area.ID).
		Scan(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"error":   false,
		"message": "Area created successfully",
		"data":    result,
	})
}

// Get area by ID
func GetArea(c *gin.Context) {
	id := c.Param("id")
	var area AreaWithCity

	if err := database.DB.Table("areas").
		Select("areas.id as id, areas.name as name, areas.city_id, cities.name as city_name, areas.created_at, areas.updated_at").
		Joins("JOIN cities ON areas.city_id = cities.id").
		Where("areas.id = ?", id).
		Scan(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Area not found",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Area fetched successfully",
		"data":    area,
	})
}

func GetAreasByCity(c *gin.Context) {
	cityIDStr := c.Query("city_id") // GET /areas?city_id=1
	if cityIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "city_id is required",
			"data":    nil,
		})
		return
	}

	// Convert string to uint
	cityID64, err := strconv.ParseUint(cityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "invalid city_id",
			"data":    nil,
		})
		return
	}
	cityID := uint(cityID64)

	var areas []AreaWithCity
	if err := database.DB.Table("areas").
    Select("areas.id, areas.name, areas.city_id, cities.name as city_name, areas.created_at, areas.updated_at").
    Joins("JOIN cities ON areas.city_id = cities.id").
    Where("areas.city_id = ?", cityID).
    Find(&areas).Error; err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{
        "error":   true,
        "message": err.Error(),
        "data":    nil,
    })
    return
}

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Areas fetched successfully",
		"data":    areas,
	})
}

// Update area
func UpdateArea(c *gin.Context) {
	id := c.Param("id")
	var area models.Area
	if err := database.DB.First(&area, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Area not found",
			"data":    nil,
		})
		return
	}

	if err := c.ShouldBindJSON(&area); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if err := database.DB.Save(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	// Return updated area with city info
	var result AreaWithCity
	if err := database.DB.Table("areas").
		Select("areas.id as area_id, areas.name as area_name, areas.city_id, cities.name as city_name, areas.created_at, areas.updated_at").
		Joins("JOIN cities ON areas.city_id = cities.id").
		Where("areas.id = ?", area.ID).
		Scan(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Area updated successfully",
		"data":    result,
	})
}

// Delete area
func DeleteArea(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Area{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Area deleted successfully",
		"data":    nil,
	})
}

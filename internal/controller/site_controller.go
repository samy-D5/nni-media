package controller

import (
	"net/http"
	"time"

	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"

	"github.com/gin-gonic/gin"
)

type SiteWithDetails struct {
	SiteID    uint      `json:"id"`
	SiteName  string    `json:"name"`
	Width     float64   `json:"width"`
	Height    float64   `json:"height"`
	Location  string    `json:"location"`
	Facing    string    `json:"facing"`
	Type      string    `json:"type"`
	Traffic   string    `json:"traffic"`
	AreaID    uint      `json:"area_id"`
	AreaName  string    `json:"area_name"`
	CityID    uint      `json:"city_id"`
	CityName  string    `json:"city_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Get all sites
func GetSites(c *gin.Context) {
	var sites []SiteWithDetails

	if err := database.DB.Table("sites").
		Select(`sites.id as site_id, sites.name as site_name, sites.width, sites.height, sites.location,
		        sites.facing, sites.type, sites.traffic,
		        sites.area_id, areas.name as area_name,
		        sites.city_id, cities.name as city_name,
		        sites.created_at, sites.updated_at`).
		Joins("JOIN areas ON sites.area_id = areas.id").
		Joins("JOIN cities ON sites.city_id = cities.id").
		Scan(&sites).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Sites fetched successfully",
		"data":    sites,
	})
}

// Create site
func CreateSite(c *gin.Context) {
	var site models.Site
	if err := c.ShouldBindJSON(&site); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	if err := database.DB.Create(&site).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	var result SiteWithDetails
	if err := database.DB.Table("sites").
		Select(`sites.id as site_id, sites.name as site_name, sites.width, sites.height, sites.location,
		        sites.facing, sites.type, sites.traffic,
		        sites.area_id, areas.name as area_name,
		        sites.city_id, cities.name as city_name,
		        sites.created_at, sites.updated_at`).
		Joins("JOIN areas ON sites.area_id = areas.id").
		Joins("JOIN cities ON sites.city_id = cities.id").
		Where("sites.id = ?", site.ID).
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
		"message": "Site created successfully",
		"data":    result,
	})
}

// Get site by ID
func GetSite(c *gin.Context) {
	id := c.Param("id")
	var site SiteWithDetails

	if err := database.DB.Table("sites").
		Select(`sites.id as site_id, sites.name as site_name, sites.width, sites.height, sites.location,
		        sites.facing, sites.type, sites.traffic,
		        sites.area_id, areas.name as area_name,
		        sites.city_id, cities.name as city_name,
		        sites.created_at, sites.updated_at`).
		Joins("JOIN areas ON sites.area_id = areas.id").
		Joins("JOIN cities ON sites.city_id = cities.id").
		Where("sites.id = ?", id).
		Scan(&site).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Site not found",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Site fetched successfully",
		"data":    site,
	})
}

// Update site
func UpdateSite(c *gin.Context) {
	id := c.Param("id")
	var site models.Site
	if err := database.DB.First(&site, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Site not found",
			"data":    nil,
		})
		return
	}

	if err := c.ShouldBindJSON(&site); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	if err := database.DB.Save(&site).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	var result SiteWithDetails
	if err := database.DB.Table("sites").
		Select(`sites.id as site_id, sites.name as site_name, sites.width, sites.height, sites.location,
		        sites.facing, sites.type, sites.traffic,
		        sites.area_id, areas.name as area_name,
		        sites.city_id, cities.name as city_name,
		        sites.created_at, sites.updated_at`).
		Joins("JOIN areas ON sites.area_id = areas.id").
		Joins("JOIN cities ON sites.city_id = cities.id").
		Where("sites.id = ?", site.ID).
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
		"message": "Site updated successfully",
		"data":    result,
	})
}

// Delete site
func DeleteSite(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Site{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Site deleted successfully",
		"data":    nil,
	})
}

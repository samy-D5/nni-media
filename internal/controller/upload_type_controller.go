package controller

import (
	"jwt-auth/internal/database"
	"jwt-auth/internal/database/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Create UploadType
func CreateUploadType(c *gin.Context) {
	var uploadType models.UploadType
	if err := c.ShouldBindJSON(&uploadType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": true, "message": err.Error()})
		return
	}

	if err := database.DB.Create(&uploadType).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"error": false, "message": "Upload type created", "data": uploadType})
}

// Get All UploadTypes
func GetUploadTypes(c *gin.Context) {
	var types []models.UploadType
	if err := database.DB.Find(&types).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"error": false, "message": "Upload types fetched", "data": types})
}

// Get Single UploadType
func GetUploadType(c *gin.Context) {
	id := c.Param("id")
	var uploadType models.UploadType

	if err := database.DB.First(&uploadType, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": true, "message": "Upload type not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"error": false, "data": uploadType})
}

// // Update UploadType
// func UpdateUploadType(c *gin.Context) {
// 	id := c.Param("id")
// 	var uploadType models.UploadType

// 	if err := database.DB.First(&uploadType, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": true, "message": "Upload type not found"})
// 		return
// 	}

// 	var input models.UploadType
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": true, "message": err.Error()})
// 		return
// 	}

// 	uploadType.Name = input.Name
// 	if err := database.DB.Save(&uploadType).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"error": false, "message": "Upload type updated", "data": uploadType})
// }

// Delete UploadType
func DeleteUploadType(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.UploadType{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"error": false, "message": "Upload type deleted"})
}

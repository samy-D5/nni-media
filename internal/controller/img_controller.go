package controller

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"jwt-auth/internal/database/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ImageController struct {
	DB     *gorm.DB
	Bucket string
	S3     *s3.Client
}

type ImgUploadWithDetails struct {
	ID           uint      `json:"id" gorm:"column:id"`
	UploadTypeID uint      `json:"upload_type_id" gorm:"column:upload_type_id"`
	UploadType   string    `json:"upload_type" gorm:"column:upload_type"`
	CityID       uint      `json:"city_id" gorm:"column:city_id"`
	CityName     string    `json:"city_name" gorm:"column:city_name"`
	AreaID       uint      `json:"area_id" gorm:"column:area_id"`
	AreaName     string    `json:"area_name" gorm:"column:area_name"`
	SiteID       uint      `json:"site_id" gorm:"column:site_id"`
	SiteName     string    `json:"site_name" gorm:"column:site_name"`
	SiteDetails  string    `json:"site_details" gorm:"column:site_details"` // <-- concatenated field
	ImgURL       string    `json:"img_url" gorm:"column:img_url"`
	UserID       uint      `json:"user_id" gorm:"column:user_id"`
	Latitude     float64   `json:"latitude" gorm:"column:latitude"`
	Longitude    float64   `json:"longitude" gorm:"column:longitude"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
}

// ✅ Init AWS S3 with ENV credentials
func NewImageController(db *gorm.DB) *ImageController {
	awsRegion := os.Getenv("AWS_REGION")
	awsBucket := os.Getenv("AWS_BUCKET_NAME")
	awsAccessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	awsSecretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")

	if awsBucket == "" || awsRegion == "" || awsAccessKey == "" || awsSecretKey == "" {
		log.Fatal("AWS credentials or bucket not set in environment variables")
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(awsRegion),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			awsAccessKey,
			awsSecretKey,
			"",
		)),
	)
	if err != nil {
		log.Fatal("AWS config error:", err)
	}

	return &ImageController{
		DB:     db,
		Bucket: awsBucket,
		S3:     s3.NewFromConfig(cfg),
	}
}

type UploadImageRequest struct {
	UploadTypeID uint `form:"upload_type_id" binding:"required"`
	CityID       uint `form:"city_id" binding:"required"`
	AreaID       uint `form:"area_id" binding:"required"`
	SiteID       uint `form:"site_id" binding:"required"`
	//UserID       uint    `form:"user_id" binding:"required"`
	Latitude  float64 `form:"latitude"`
	Longitude float64 `form:"longitude"`
}

func (ic *ImageController) UploadImage(c *gin.Context) {
	var req UploadImageRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "Invalid request payload",
			"data":    nil,
		})
		return
	}
	fmt.Print("Uploaded Request body: ", req)

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   true,
			"message": "No file uploaded",
			"data":    nil,
		})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "File open failed",
			"data":    nil,
		})
		return
	}
	defer src.Close()

	uploader := manager.NewUploader(ic.S3)

	key := fmt.Sprintf("uploads/%d-%s", time.Now().Unix(), file.Filename)
	_, err = uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(ic.Bucket),
		Key:    aws.String(key),
		Body:   src,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "S3 upload failed",
			"data":    err.Error(),
		})
		return
	}

	userData, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "User not authenticated",
			"data":    nil,
		})
		return
	}

	user := userData.(models.User) // safe cast

	upload := models.ImgUpload{
		UploadTypeID: req.UploadTypeID,
		CityID:       req.CityID,
		AreaID:       req.AreaID,
		SiteID:       req.SiteID,
		ImgURL:       fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", ic.Bucket, os.Getenv("AWS_REGION"), key),
		UserID:       user.ID,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
	}

	if err := ic.DB.Create(&upload).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Database save failed",
			"data":    nil,
		})
		return
	}

	// 🔹 Fetch with details (join upload_types, cities, areas, sites)
	var uploaded ImgUploadWithDetails
	if err := ic.DB.Table("img_uploads").
		Select(`img_uploads.id, img_uploads.upload_type_id, upload_types.name as upload_type,
                img_uploads.city_id, cities.name as city_name,
                img_uploads.area_id, areas.name as area_name,
                img_uploads.site_id, sites.name as site_name,
				CONCAT(sites.name, '-', sites.location, ' f ', sites.facing, '-', sites.type, '-', sites.width, 'x', sites.height) AS site_details,
                img_uploads.img_url, img_uploads.user_id,
                img_uploads.latitude, img_uploads.longitude, img_uploads.created_at`).
		Joins("JOIN upload_types ON img_uploads.upload_type_id = upload_types.id").
		Joins("JOIN cities ON img_uploads.city_id = cities.id").
		Joins("JOIN areas ON img_uploads.area_id = areas.id").
		Joins("JOIN sites ON img_uploads.site_id = sites.id").
		Where("img_uploads.id = ?", upload.ID).
		Find(&uploaded).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to fetch uploaded image details",
			"data":    nil,
		})
		return
	}
	fmt.Println("final payload uploaded image: ", uploaded)

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Image uploaded successfully",
		"data":    uploaded,
	})
}

// ---------- Fetch All Images ----------
func (ic *ImageController) GetImages(c *gin.Context) {
	var uploads []ImgUploadWithDetails

	if err := ic.DB.Table("img_uploads").
		Select(`img_uploads.id, img_uploads.upload_type_id, upload_types.name as upload_type,
            img_uploads.city_id, cities.name as city_name,
            img_uploads.area_id, areas.name as area_name,
            img_uploads.site_id, sites.name as site_name,
			CONCAT(sites.name, '-', sites.location, ' f ', sites.facing, '-', sites.type, '-', sites.width, 'x', sites.height) AS site_details,
            img_uploads.img_url, img_uploads.user_id,
            img_uploads.latitude, img_uploads.longitude, img_uploads.created_at`).
		Joins("LEFT JOIN upload_types ON img_uploads.upload_type_id = upload_types.id").
		Joins("LEFT JOIN cities ON img_uploads.city_id = cities.id").
		Joins("LEFT JOIN areas ON img_uploads.area_id = areas.id").
		Joins("LEFT JOIN sites ON img_uploads.site_id = sites.id").
		Scan(&uploads).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to fetch images",
			"data":    nil,
		})
		return
	}
	fmt.Println("Rows fetched:", ic.DB.RowsAffected)

	fmt.Println("uploads:", uploads)

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Images fetched successfully",
		"data":    uploads,
	})
}

// ---------- Fetch Recent 10 Uploaded Images ----------
func (ic *ImageController) GetRecentImages(c *gin.Context) {

	// ✅ Get user_id from context (set by AuthMiddleware)
	userObj, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"message": "Unauthorized: User ID not found in token",
			"data":    nil,
		})
		return
	}
	user := userObj.(models.User) // Type assertion
	userID := user.ID

	var siteDetails []string

	if err := ic.DB.Table("img_uploads").
		Select(`CONCAT(
			COALESCE(sites.name, ''), '-', 
			COALESCE(sites.location, ''), ' f ', 
			COALESCE(sites.facing, ''), '-', 
			COALESCE(sites.type, ''), '-', 
			COALESCE(CAST(sites.width AS CHAR), ''), 'x', 
			COALESCE(CAST(sites.height AS CHAR), '')
		) AS site_details`).
		Joins("LEFT JOIN sites ON img_uploads.site_id = sites.id").
		Where("img_uploads.user_id = ?", userID). // ✅ Filter by user
		Order("img_uploads.created_at DESC").
		Limit(10).
		Pluck("site_details", &siteDetails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to fetch recent site details",
			"data":    nil,
		})
		return
	}

	 // ✅ Check if user has no images
    if len(siteDetails) == 0 {
        c.JSON(http.StatusOK, gin.H{
            "error":   false,
            "message": "No images uploaded yet",
            "data":    []string{}, // empty array
        })
        return
    }

	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Recent images fetched successfully",
		"data":    siteDetails,
	})
}

// ---------- Download Image (presigned URL) ----------
func (ic *ImageController) DownloadImage(c *gin.Context) {
	id := c.Param("id")

	var image struct {
		models.ImgUpload
		UploadType  string `json:"upload_type"`
		CityName    string `json:"city_name"`
		AreaName    string `json:"area_name"`
		SiteName    string `json:"site_name"`
		SiteDetails string `json:"site_details"`
	}

	if err := ic.DB.Table("img_uploads AS i").
		Select(`i.*,
		t.name AS upload_type,
		c.name AS city_name, 
		a.name AS area_name, 
		s.name AS site_name,
		CONCAT(s.name, '-', s.location, ' f ', s.facing, '-', s.type, '-', s.width, 'x', s.height) AS site_details`).
		Joins("JOIN upload_types t ON i.upload_type_id = t.id").
		Joins("JOIN cities c ON i.city_id = c.id").
		Joins("JOIN areas a ON i.area_id = a.id").
		Joins("JOIN sites s ON i.site_id = s.id").
		Where("i.id = ?", id).
		First(&image).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Image not found",
			"data":    nil,
		})
		return
	}

	// Extract the S3 key properly
	// Assuming URL format: https://bucket.s3.region.amazonaws.com/key
	prefix := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/", ic.Bucket, os.Getenv("AWS_REGION"))
	key := image.ImgURL
	if len(image.ImgURL) > len(prefix) {
		key = image.ImgURL[len(prefix):]
	}

	presigner := s3.NewPresignClient(ic.S3)
	url, err := presigner.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(ic.Bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(5*time.Minute))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "Failed to create presigned URL",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error":        false,
		"message":      "Presigned URL generated successfully",
		"download_url": url.URL,
		"data":         image,
	})
}

// ---------- Delete Image ----------
func (ic *ImageController) DeleteImage(c *gin.Context) {
	id := c.Param("id")

	var image struct {
		models.ImgUpload
		UploadType string `json:"upload_type"`
		CityName   string `json:"city_name"`
		AreaName   string `json:"area_name"`
		SiteName   string `json:"site_name"`
	}

	// Fetch details before deleting
	if err := ic.DB.Table("img_uploads AS i").
		Select("i.*, t.name AS upload_type, c.name AS city_name, a.name AS area_name, s.name AS site_name").
		Joins("LEFT JOIN upload_types t ON i.upload_type_id = t.id").
		Joins("LEFT JOIN cities c ON i.city_id = c.id").
		Joins("LEFT JOIN areas a ON i.area_id = a.id").
		Joins("LEFT JOIN sites s ON i.site_id = s.id").
		Where("i.id = ?", id).
		First(&image).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"message": "Image not found",
			"data":    nil,
		})
		return
	}
	//var upload models.ImgUpload
	// if err := ic.DB.First(&upload, id).Error; err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{
	// 		"error":   true,
	// 		"message": "Image not found",
	// 		"data":    nil,
	// 	})
	// 	return
	// }

	// Extract the S3 key properly
	prefix := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/", ic.Bucket, os.Getenv("AWS_REGION"))
	key := image.ImgURL
	if len(image.ImgURL) > len(prefix) {
		key = image.ImgURL[len(prefix):]
	}

	_, err := ic.S3.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(ic.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"message": "S3 delete failed",
			"data":    nil,
		})
		return
	}

	ic.DB.Delete(&image.ImgUpload, id)
	c.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Image deleted successfully",
		"data":    image,
	})
}

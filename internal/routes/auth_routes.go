package routes

import (
	"jwt-auth/internal/controller"
	"jwt-auth/internal/database"
	"jwt-auth/internal/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine) {
	// Public
	r.POST("/login", controller.Login)

	// Protected
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/refresh", controller.Refresh)
		protected.POST("/logout", controller.Logout)

		//City routes (both User + Admin can view)
		protected.GET("/cities", controller.GetCities)
		protected.GET("/cities/:id", controller.GetCity)

		// Area routes (both User + Admin can view)
		protected.GET("/areas", controller.GetAreas)
		protected.GET("/areas/:id", controller.GetArea)
		protected.GET("areas/filter/:city-id", controller.GetAreasByCity)

		// Site routes (both User + Admin can view)
		protected.GET("/sites", controller.GetSites)
		protected.GET("/sites/:id", controller.GetSite)

		// Upload Image Types (both User + Admin can view)
		protected.GET("/upload_img_types", controller.GetUploadTypes)
		protected.GET("/upload_img_types/:id", controller.GetUploadType)

		// Image Routes (both User + Admin can upload)
		ic := controller.NewImageController(database.DB)
		protected.POST("/images/upload", ic.UploadImage)
		protected.GET("/images", ic.GetImages) // list all
		protected.GET("/images/recent10", ic.GetRecentImages)
	}

	// Admin-only routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
	{
		admin.POST("/users", controller.CreateUser)
		admin.GET("/users", controller.GetUsers)
		admin.GET("/users/:id", controller.GetUserByID)
		admin.PUT("/users/:id", controller.UpdateUser)
		admin.DELETE("/users/:id", controller.DeleteUser)

		// ---------------Image management-----------------
		ic := controller.NewImageController(database.DB)
		//admin.GET("/images", ic.GetImages)                  // list all
		admin.GET("/images/download/:id", ic.DownloadImage) // download
		admin.DELETE("/images/:id", ic.DeleteImage)         // delete

		// ---------------- City Management ----------------
		//cc := controller.NewCityController(database.DB)
		admin.POST("/cities", controller.CreateCity)
		// admin.GET("/cities", controller.GetCities)
		// admin.GET("/cities/:id", controller.GetCity)
		admin.PUT("/cities/:id", controller.UpdateCity)
		admin.DELETE("/cities/:id", controller.DeleteCity)

		// ---------------- Area Management ----------------
		//ac := controller.NewAreaController(database.DB)
		admin.POST("/areas", controller.CreateArea)
		// admin.GET("/areas", controller.GetAreas)
		// admin.GET("/areas/:id", controller.GetArea)
		admin.PUT("/areas/:id", controller.UpdateArea)
		admin.DELETE("/areas/:id", controller.DeleteArea)

		// ---------------- Site Management ----------------
		//sc := controller.NewSiteController(database.DB)
		admin.POST("/sites", controller.CreateSite)
		// admin.GET("/sites", controller.GetSites)
		// admin.GET("/sites/:id", controller.GetSite)
		admin.PUT("/sites/:id", controller.UpdateSite)
		admin.DELETE("/sites/:id", controller.DeleteSite)

		// ---------------- Upload Image Types Management ----------------
		admin.POST("/upload_img_types", controller.CreateUploadType)
		//admin.PUT("/upload_img_types/:id", controller.UpdateUploadImgType)
		admin.DELETE("/upload_img_types/:id", controller.DeleteUploadType)

	}
}

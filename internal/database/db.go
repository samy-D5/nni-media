package database

import (
	"fmt"
	"log"
	"os"

	"jwt-auth/internal/database/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// ⚡ Read DB connection from environment variables
	// Example: export DB_USER=root DB_PASS=password DB_HOST=127.0.0.1 DB_PORT=3306 DB_NAME=mydb
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	if user == "" || pass == "" || host == "" || port == "" || name == "" {
		log.Fatal("Database environment variables not set")
	}

	// DSN (Data Source Name) for MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	// Connect
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run AutoMigrate (optional, will sync struct models with DB tables)
	err = DB.AutoMigrate(
		&models.User{},
		// &models.City{},
		// &models.Area{},
		// &models.Site{},
		// &models.UploadType{},
		// &models.ImgUpload{},
		// &models.Task{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("✅ Database connected successfully")
}

//dsn := "root:admin@tcp(127.0.0.1:3306)/db-table?parseTime=true"

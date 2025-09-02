package main

import (
	"github.com/gin-gonic/gin"
	"jwt-auth/internal/database"
	"jwt-auth/internal/routes"
)

func main() {
	// Connect DB
	database.ConnectDatabase()

	// Init router
	r := gin.Default()

	// Routes
	routes.AuthRoutes(r)

	// Start server
	r.Run(":8080")
}

package main

import (
	"fmt"
	"novalux-backend/internal/config"
	"novalux-backend/internal/database"
	"novalux-backend/internal/middleware"
	"novalux-backend/internal/module"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load env config
	config.LoadEnv()

	// Connect DB
	db := database.Connect()

	// Run migrations (models.Migrate is in internal/database/models.go)
	database.Migrate(db)

	// Setup Gin
	r := gin.Default()

	// Middleware: CORS
	r.Use(middleware.CORSMiddleware())

	// Register application routes (modules)
	module.RegisterRoutes(r)

	// Start server
	addr := fmt.Sprintf(":%s", config.Cfg.Port)
	r.Run(addr)
}

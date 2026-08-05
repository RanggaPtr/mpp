package main

import (
	"time"

	"github.com/ndollem/mpp/apps/api/internal/config"
	"github.com/ndollem/mpp/apps/api/internal/database"
	"github.com/ndollem/mpp/apps/api/internal/router"
	"github.com/ndollem/mpp/apps/api/pkg/jwt"
	"github.com/ndollem/mpp/apps/api/pkg/logger"

	"github.com/gin-gonic/gin"
)

func init() {
	// Force UTC timezone for the entire application
	// This ensures all time.Now() calls return UTC time
	time.Local = time.UTC
}

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	if err := logger.Initialize(cfg.Server.Env); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	logger.Info("Starting Tuai API")

	// Validate JWT secret configuration
	if err := jwt.ValidateSecret(cfg.Server.Env); err != nil {
		logger.Fatal("JWT secret validation failed: " + err.Error())
	}
	logger.Info("JWT secret validation passed")

	// Initialize database
	db, err := database.New(cfg.Database.GetDSN())
	if err != nil {
		logger.Fatal("Failed to connect to database: " + err.Error())
	}
	defer db.Close()

	logger.Info("Database connected successfully")

	// Initialize Gin router
	ginRouter := gin.New() // Use gin.New() instead of gin.Default() since we use custom middleware

	// Setup routes (all modules initialized inside router)
	router.Setup(ginRouter, db.Pool, cfg)

	// Start server
	serverAddr := ":" + cfg.Server.Port
	logger.Info("Starting server on " + serverAddr + " (Environment: " + cfg.Server.Env + ")")

	if err := ginRouter.Run(serverAddr); err != nil {
		logger.Fatal("Failed to start server")
	}
}

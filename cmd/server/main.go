package main

import (
	"fmt"

	"project-management/configs"
	"project-management/container"
	"project-management/internal/middleware"
	"project-management/platform/database"
	"project-management/platform/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Load config
	cfg, err := configs.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// Init logger
	if err := logger.Init("development"); err != nil {
		panic(fmt.Sprintf("failed to init logger: %v", err))
	}
	defer logger.Log.Sync()

	// Connect to DB
	db, err := database.NewPostgresDB(cfg.DSN())
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()
	logger.Info("connected to database")

	// Wire dependencies
	c := container.New(db, cfg.JWTSecret, cfg.JWTExpiryHours)

	// Setup Gin router
	r := gin.Default()

	// Public routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/signup", c.AuthHandler.Signup)
		auth.POST("/login", c.AuthHandler.Login)
	}

	// Protected routes (require valid JWT)
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Profile: admin only — list all users
		api.GET("/auth/profile", middleware.RequireRole("admin"), c.AuthHandler.Profile)

		// Dashboard — any authenticated user
		api.GET("/dashboard", c.TaskHandler.Dashboard)

		// Tasks
		tasks := api.Group("/tasks")
		{
			// Admin can create and list all; users get their own tasks via ListTasks
			tasks.POST("", middleware.RequireRole("admin"), c.TaskHandler.CreateTask)
			tasks.GET("", c.TaskHandler.ListTasks)
			tasks.GET("/:id", c.TaskHandler.GetTask)
			tasks.PUT("/:id", c.TaskHandler.UpdateTask)
			tasks.PATCH("/:id/status", c.TaskHandler.UpdateTaskStatus)
			tasks.DELETE("/:id", c.TaskHandler.DeleteTask)
		}
	}

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("starting server", zap.String("addr", addr))

	if err := r.Run(addr); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}

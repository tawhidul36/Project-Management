package container

import (
	"database/sql"

	db "project-management/db/sqlc"
	"project-management/internal/handler"
	"project-management/internal/repository"
	"project-management/internal/service"
)

// Container holds all application dependencies
type Container struct {
	AuthHandler *handler.AuthHandler
	TaskHandler *handler.TaskHandler
}

// New builds and wires all dependencies
func New(sqlDB *sql.DB, jwtSecret string, jwtExpiry int) *Container {
	queries := db.New(sqlDB)

	// Repositories
	authRepo := repository.NewAuthRepository(queries)
	taskRepo := repository.NewTaskRepository(queries)

	// Services
	authSvc := service.NewAuthService(authRepo, jwtSecret, jwtExpiry)
	taskSvc := service.NewTaskService(taskRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	taskHandler := handler.NewTaskHandler(taskSvc)

	return &Container{
		AuthHandler: authHandler,
		TaskHandler: taskHandler,
	}
}

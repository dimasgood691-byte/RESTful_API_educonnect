package routes

import (
	"educonnect-api/config"
	"educonnect-api/handlers"
	"educonnect-api/middleware"
	"educonnect-api/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, db *gorm.DB, cfg *config.Config) {
	authHandler := handlers.NewAuthHandler(db, cfg)
	materialHandler := handlers.NewMaterialHandler(db)
	assignmentHandler := handlers.NewAssignmentHandler(db)

	api := e.Group("/gateway")

	// Auth (Public)
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("", middleware.JWTAuth(cfg))
	protected.GET("/users/profile", authHandler.GetProfile)

	// Material routes
	materials := protected.Group("/materials")
	materials.GET("", materialHandler.GetAll)
	materials.GET("/:id", materialHandler.GetByID)
	materials.POST("", materialHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	materials.PUT("/:id", materialHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	materials.DELETE("/:id", materialHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))

	// Assignment routes
	assignments := protected.Group("/assignments")
	assignments.GET("", assignmentHandler.GetAll)
	assignments.GET("/:id", assignmentHandler.GetByID)
	assignments.POST("", assignmentHandler.Create, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.PUT("/:id", assignmentHandler.Update, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.DELETE("/:id", assignmentHandler.Delete, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.POST("/:id/submit", assignmentHandler.Submit, middleware.RequireRole(models.RoleStudent))
}

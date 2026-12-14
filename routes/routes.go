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
	userHandler := &handlers.UserHandler{DB: db}
	adminAnalyticsHandler := handlers.NewAdminAnalyticsHandler(db)
	materialHandler := handlers.NewMaterialHandler(db)
	assignmentHandler := handlers.NewAssignmentHandler(db)
	quizHandler := handlers.NewQuizHandler(db)
	scheduleHandler := handlers.NewScheduleHandler(db)
	gradeHandler := handlers.NewGradeHandler(db)
	forumHandler := handlers.NewForumHandler(db)
	announcementHandler := handlers.NewAnnouncementHandler(db)
	calendarHandler := handlers.NewCalendarHandler(db)
	aiHandler := handlers.NewAIHandler(db, cfg)

	api := e.Group("/gateway")

	// Auth (Public)
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("", middleware.JWTAuth(cfg))
	protected.GET("/users/profile", authHandler.GetProfile)

	// User managament routes (admin)
	users := protected.Group("/users")
	users.GET("", userHandler.GetAll, middleware.RequireRole(models.RoleAdmin))
	users.POST("", userHandler.Create, middleware.RequireRole(models.RoleAdmin))

	// Admin analytics routes
	protected.GET(
		"/admin/analytics/login-participation",
		adminAnalyticsHandler.GetLoginParticipation,
		middleware.RequireRole(models.RoleAdmin),
	)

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
	assignments.GET(
		"/submissions",
		assignmentHandler.GetSubmissions,
		middleware.RequireRole(models.RoleAdmin, models.RoleTeacher),
	)
	assignments.GET(
		"/my-submissions",
		assignmentHandler.GetMySubmissions,
		middleware.RequireRole(models.RoleStudent),
	)
	assignments.PUT(
		"/submissions/:id/grade",
		assignmentHandler.GradeSubmission,
		middleware.RequireRole(models.RoleAdmin, models.RoleTeacher),
	)
	assignments.GET("/:id", assignmentHandler.GetByID)
	assignments.POST("", assignmentHandler.Create, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.PUT("/:id", assignmentHandler.Update, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.DELETE("/:id", assignmentHandler.Delete, middleware.RequireRole(models.RoleAdmin, models.RoleTeacher))
	assignments.POST("/:id/submit", assignmentHandler.Submit, middleware.RequireRole(models.RoleStudent))

	// Quiz routes
	quizzes := protected.Group("/quizzes")
	quizzes.GET("", quizHandler.GetAll)
	quizzes.GET("/:id", quizHandler.GetByID)
	quizzes.POST("", quizHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	quizzes.PUT("/:id", quizHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	quizzes.DELETE("/:id", quizHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	quizzes.POST("/:id/submit", quizHandler.Submit, middleware.RequireRole(models.RoleStudent))

	// Schedule routes
	schedules := protected.Group("/schedules")
	schedules.GET("", scheduleHandler.GetAll)
	schedules.GET("/:id", scheduleHandler.GetByID)
	schedules.POST("", scheduleHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	schedules.PUT("/:id", scheduleHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	schedules.DELETE("/:id", scheduleHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))

	// Grades routes
	grades := protected.Group("/grades")
	grades.GET("", gradeHandler.GetAll)
	grades.GET("/:id", gradeHandler.GetByID)
	grades.POST("", gradeHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	grades.PUT("/:id", gradeHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	grades.DELETE("/:id", gradeHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))

	// Forum routes
	threads := protected.Group("/forum/threads")
	threads.GET("", forumHandler.GetThreads)
	threads.GET("/:id", forumHandler.GetThreadByID)
	threads.POST("", forumHandler.CreateThread)
	threads.PUT("/:id", forumHandler.UpdateThread)
	threads.DELETE("/:id", forumHandler.DeleteThread)
	threads.POST("/:id/replies", forumHandler.CreateReply)

	// Announcement routes
	announcements := protected.Group("/announcements")
	announcements.GET("", announcementHandler.GetAll)
	announcements.GET("/:id", announcementHandler.GetByID)
	announcements.POST("", announcementHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	announcements.PUT("/:id", announcementHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	announcements.DELETE("/:id", announcementHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))

	// Calendar routes
	calendar := protected.Group("/calendar")
	calendar.GET("", calendarHandler.GetAll)
	calendar.GET("/:id", calendarHandler.GetByID)
	calendar.POST("", calendarHandler.Create, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	calendar.PUT("/:id", calendarHandler.Update, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))
	calendar.DELETE("/:id", calendarHandler.Delete, middleware.RequireRole(models.RoleTeacher, models.RoleAdmin))

	// AI routes
	ai := protected.Group("/ai")
	ai.GET("/history", aiHandler.GetHistory)
	ai.DELETE("/history", aiHandler.ClearHistory)
	ai.POST("/chat", aiHandler.Chat)
}

package routes

import (
	"go-rest-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db interface{}, jwtSecret string) *gin.Engine {
	router := gin.Default()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, jwtSecret)
	userHandler := handlers.NewUserHandler(db)
	healthHandler := handlers.NewHealthHandler(db)

	// Health routes (public)
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/health/simple", healthHandler.SimpleHealth)

	// Auth routes
	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", handlers.AuthMiddleware(jwtSecret), authHandler.Logout)
	}

	// User routes
	users := router.Group("/users")
	users.Use(handlers.AuthMiddleware(jwtSecret))
	{
		users.GET("/profile", userHandler.GetProfile)
		users.GET("/", handlers.RBACMiddleware("admin"), userHandler.GetAllUsers)
		users.PUT("/:id", handlers.RBACMiddleware("admin"), userHandler.UpdateUser)
		users.DELETE("/:id", handlers.RBACMiddleware("admin"), userHandler.DeleteUser)
	}

	return router
}

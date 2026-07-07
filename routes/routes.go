package routes

import (
	"github.com/gin-gonic/gin"
	_ "github.com/muhammadibnudmk/bookstore-api/docs" // generated Swagger spec
	"github.com/muhammadibnudmk/bookstore-api/handlers"
	"github.com/muhammadibnudmk/bookstore-api/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// SetupRoutes registers all application routes on the given Gin engine.
func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// health + swagger UI
	router.GET("/health", handlers.Health)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	bookHandler := handlers.NewBookHandler(db)
	authHandler := handlers.NewAuthHandler(db)

	api := router.Group("/api/v1")

	// public routes
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)
	api.GET("/books", bookHandler.GetBooks)
	api.GET("/books/:id", bookHandler.GetBook)

	// protected routes (require a valid JWT)
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	protected.POST("/books", bookHandler.CreateBook)
	protected.PUT("/books/:id", bookHandler.UpdateBook)
	protected.DELETE("/books/:id", bookHandler.DeleteBook)
}

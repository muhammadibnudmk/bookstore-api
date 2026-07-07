// @title           Bookstore REST API
// @version         1.0
// @description     REST API for bookstore management with JWT authentication.
// @host            localhost:8080
// @BasePath        /
// @schemes         http
// @license.name    MIT
// @license.url     https://opensource.org/license/mit
// @securityDefinitions.apikey BearerAuth
// @in   header
// @name Authorization
// @description "Type 'Bearer {token}' (without quotes)."
package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/muhammadibnudmk/bookstore-api/config"
	"github.com/muhammadibnudmk/bookstore-api/models"
	"github.com/muhammadibnudmk/bookstore-api/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: could not load .env, relying on OS env: %v", err)
	}

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := db.AutoMigrate(&models.Book{}, &models.User{}); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}

	r := gin.Default()
	routes.SetupRoutes(r, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

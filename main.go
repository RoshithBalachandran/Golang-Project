package main

import (
	"car-service/database"
	"car-service/routes"
	// "car-service/seeders"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load env
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	// Default router
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5500", "http://127.0.0.1:5500"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Static("/Admin-Dashbord", "./Admin-dashbord")

	// Connect to database
	database.ConnectDB()

	// Register routes
	routes.Router(r)

	// Run server
	log.Println("Port running on http://localhost:8080")
	r.Run(":8080")
}

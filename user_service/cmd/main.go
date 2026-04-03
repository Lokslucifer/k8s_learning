package main

import (
	"log"
	"os"
	"strconv"
	"user-service/handlers"
	"user-service/repository"
	"user-service/services"

	"github.com/gin-gonic/gin"

)

func main() {

	r := gin.Default()

	inMemoryRepo := repository.NewInMemoryDB()

	service := services.NewService(inMemoryRepo)

	handler := handlers.NewHandler(service)
	backend := r.Group("/api")
	backend.GET("/health", handler.GetHealthHandler)  //checked
	backend.GET("/users", handler.GetAllUsersHandler) //checked
	backend.POST("/users", handler.CreateUserHandler)
	portNum := os.Getenv("PORT")

	if portNum == "" {
		log.Fatalf("PORT not set in environment")
	}

	// Optional: validate it's a number
	if _, err := strconv.Atoi(portNum); err != nil {
		log.Fatalf("Invalid PORT value: %v", err)
	}

	// Run server on the given port
	err := r.Run(":" + portNum)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

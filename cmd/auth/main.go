package main

import (
	"fmt"
	"log"
	"net/http"

	"auth-service/internal/handler"
	"auth-service/internal/repository"
	"auth-service/internal/service"
)

func main() {
	// Initialize layers via Dependency Injection
	userRepo := repository.NewInMemoryUserRepo()
	authService := service.NewAuthService(userRepo)
	httpHandler := handler.NewHandler(authService)

	// Routes
	http.HandleFunc("/register", httpHandler.Register)
	http.HandleFunc("/login", httpHandler.Login)
	http.HandleFunc("/validate", httpHandler.Validate)

	fmt.Println("Auth Service running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
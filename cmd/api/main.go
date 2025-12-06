package main

import (
	"database/sql"
	"log"

	"github.com/Godthnw/crm-backend-go/internal/delivery/http"
	"github.com/Godthnw/crm-backend-go/internal/delivery/http/middleware"
	"github.com/Godthnw/crm-backend-go/internal/repository"
	"github.com/Godthnw/crm-backend-go/internal/usecase"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
)

func main() {
	// Database Connection
	db, err := sql.Open("postgres", "postgres://root:P@ssw0rd@localhost:5432/crm_db?sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize Echo
	e := echo.New()

	// Global Middleware
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())
	e.Use(middleware.Logger())

	// Initialize Repositories
	customerRepo := repository.NewPostgresCustomerRepository(db)
	// userRepo := repository.NewPostgresUserRepository(db) // Similar implementation

	// Initialize Use Cases
	customerUC := usecase.NewCustomerUseCase(customerRepo)
	// authUC := usecase.NewAuthUseCase(userRepo)

	// Public Routes
	// publicGroup := e.Group("/api/v1")
	// http.NewAuthHandler(publicGroup, authUC)

	// Protected Routes (with JWT)
	protectedGroup := e.Group("/api/v1")
	protectedGroup.Use(middleware.JWTAuth())
	http.NewCustomerHandler(protectedGroup, customerUC)

	// Start Server
	log.Println("Server starting on :8080")
	if err := e.Start(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

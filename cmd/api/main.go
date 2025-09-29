package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"

	apiHandler "tasky-api/internal/api/handler"
	apiMiddleware "tasky-api/internal/api/middleware"
	"tasky-api/internal/repository/mysql"
	"tasky-api/internal/service"
)

func main() {
	// Load test environment variables if running tests
	if os.Getenv("TESTING") == "true" {
		if err := godotenv.Load("../test.env"); err != nil {
			log.Printf("Warning: test.env file not found, using environment variables")
		}
	} else {
		// Load environment variables in non-test mode
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: .env file not found, using environment variables")
		}
	}

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	taskRepo := mysql.NewTaskRepository(db)
	userRepo := mysql.NewUserRepository(db)

	// Initialize services
	authSvc := service.NewAuthService(os.Getenv("JWT_SECRET"), userRepo)
	taskSvc := service.NewTaskService(taskRepo)

	// Initialize handlers
	authHandler := apiHandler.NewAuthHandler(authSvc)
	taskHandler := apiHandler.NewTaskHandler(taskSvc)

	// Create router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Initialize health handler
	healthHandler := apiHandler.NewHealthHandler()

	// Public routes
	r.Route("/api/v1", func(r chi.Router) {
		// Health check
		healthHandler.RegisterRoutes(r)

		// Auth routes
		authHandler.RegisterRoutes(r)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(apiMiddleware.AuthMiddleware(authSvc))
			taskHandler.RegisterRoutes(r)
		})
	})

	// Start server
	server := &http.Server{
		Addr:         ":" + getEnv("PORT", "8080"),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// initDB initializes the database connection
func initDB() (*sqlx.DB, error) {
	dsn := getEnv("DB_DSN", "root:root@tcp(localhost:3306)/tasky?parseTime=true")
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to database")
	return db, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

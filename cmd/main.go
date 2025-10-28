package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	userservice "novalift/internal/modules/user/application/service"
	userdomain "novalift/internal/modules/user/domain/service"
	"novalift/internal/modules/user/infrastructure/repository"
	"novalift/internal/platform/auth"
	"novalift/internal/platform/crypto"
	"novalift/internal/platform/db"
	"novalift/internal/platform/graphql"
	"novalift/internal/platform/graphql/resolvers"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	// Load environment variables from .env if present
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}
	// Database connection
	connString := getEnv("DATABASE_URL", "postgresql://user:password@localhost:5432/novalift?sslmode=disable")
	log.Printf("Using DATABASE_URL: %s", connString)
	pool, err := db.NewPool(context.Background(), connString)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize dependencies
	userRepo := repository.NewSQLCUserRepository(pool)
	userDomainService := userdomain.NewUserDomainService(userRepo)
	passwordHasher := crypto.NewPasswordHasher()
	tokenGenerator := auth.NewJWTGenerator(getEnv("JWT_SECRET", "your-secret-key"), 24*time.Hour)

	// Initialize application service
	userAppService := userservice.NewUserApplicationService(
		userRepo,
		userDomainService,
		passwordHasher,
		tokenGenerator,
	)

	// Initialize GraphQL resolver
	resolver := resolvers.NewResolver(userAppService)

	// Create GraphQL handler
	srv := handler.NewDefaultServer(graphql.NewExecutableSchema(graphql.Config{
		Resolvers: resolver,
	}))

	// Add CORS middleware for Apollo Studio
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	// Setup routes with CORS
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", c.Handler(srv))

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	log.Printf("GraphQL playground available at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

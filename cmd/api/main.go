package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	identityHandler "game-backend-platform/internal/identity/handler"
	identityRepository "game-backend-platform/internal/identity/repository"
	identityService "game-backend-platform/internal/identity/service"
	"game-backend-platform/internal/middleware"
	"game-backend-platform/internal/platform/cache"
	"game-backend-platform/internal/platform/database"
	"game-backend-platform/internal/platform/token"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	db, err := database.NewPostgres()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedis()
	if err != nil {
		log.Fatalf("redis connection failed: %v", err)
	}
	defer redisClient.Close()

	tokenService, err := token.NewTokenService()
	if err != nil {
		log.Fatalf("token service init failed: %v", err)
	}

	userRepo := identityRepository.NewUserRepository(db)
	refreshTokenRepo := identityRepository.NewRefreshTokenRepository(redisClient)
	authService := identityService.NewAuthService(userRepo, refreshTokenRepo, tokenService)
	authHandler := identityHandler.NewAuthHandler(authService)
	authMiddleware := middleware.NewAuthMiddleware(tokenService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"db":     "connected",
			"redis":  "connected",
		})
	})

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", authMiddleware.RequireAuth(), authHandler.Me)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
		}
	}

	log.Printf("server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
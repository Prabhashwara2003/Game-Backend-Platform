// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @title Game Backend Platform API
// @version 1.0
// @description Backend API for player accounts, profiles, progression, cloud save, and inventory.
// @host localhost:8080
// @BasePath /api/v1

package main

import (
	"log"
	"os"
	_ "game-backend-platform/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"


	identityHandler "game-backend-platform/internal/identity/handler"
	identityRepository "game-backend-platform/internal/identity/repository"
	identityService "game-backend-platform/internal/identity/service"
	"game-backend-platform/internal/middleware"
	"game-backend-platform/internal/platform/cache"
	"game-backend-platform/internal/platform/database"
	"game-backend-platform/internal/platform/token"

	profileHandler "game-backend-platform/internal/profile/handler"
	profileRepository "game-backend-platform/internal/profile/repository"
	profileService "game-backend-platform/internal/profile/service"

	saveHandler "game-backend-platform/internal/save/handler"
	saveRepository "game-backend-platform/internal/save/repository"
	saveService "game-backend-platform/internal/save/service"

	inventoryHandler "game-backend-platform/internal/inventory/handler"
	inventoryRepository "game-backend-platform/internal/inventory/repository"
	inventoryService "game-backend-platform/internal/inventory/service"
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

	profileRepo := profileRepository.NewProfileRepository(db)
	profileSvc := profileService.NewProfileService(profileRepo)
	profileH := profileHandler.NewProfileHandler(profileSvc)

	saveRepo := saveRepository.NewSaveRepository(db)
	saveSvc := saveService.NewSaveService(saveRepo)
	saveH := saveHandler.NewSaveHandler(saveSvc)

	inventoryRepo := inventoryRepository.NewInventoryRepository(db)
	inventorySvc := inventoryService.NewInventoryService(inventoryRepo)
	inventoryH := inventoryHandler.NewInventoryHandler(inventorySvc)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"db":     "connected",
			"redis":  "connected",
		})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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

	profile := api.Group("/profile")
	profile.Use(authMiddleware.RequireAuth())
	{
		profile.GET("/me", profileH.GetMe)
		profile.PUT("/me", profileH.UpdateMe)
		profile.POST("/xp", profileH.AddXP)
	}

	save := api.Group("/save")
	save.Use(authMiddleware.RequireAuth())
	{
		save.GET("", saveH.GetSave)
		save.PUT("", saveH.UpdateSave)
	}

	inventory := api.Group("/inventory")
	inventory.Use(authMiddleware.RequireAuth())
	{
		inventory.GET("", inventoryH.GetInventory)
		inventory.POST("/items", inventoryH.AddItem)
		inventory.PUT("/items/:item_id", inventoryH.UpdateItemQuantity)
		inventory.DELETE("/items/:item_id", inventoryH.DeleteItem)
	}

	log.Printf("server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
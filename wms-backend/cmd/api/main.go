package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/wms/wms-backend/internal/config"
	"github.com/wms/wms-backend/internal/handler"
	"github.com/wms/wms-backend/internal/infra/db"
	"github.com/wms/wms-backend/internal/infra/logger"
	"github.com/wms/wms-backend/internal/infra/redis"
	"github.com/wms/wms-backend/internal/middleware"
	"github.com/wms/wms-backend/internal/repository/postgres"
	"github.com/wms/wms-backend/internal/service"
)

func main() {
	// Load .env if present (dev convenience).
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	gormDB, err := db.Open(cfg.DatabaseURL, log)
	if err != nil {
		log.Fatal().Err(err).Msg("db open failed")
	}

	if err := db.AutoMigrate(gormDB, log); err != nil {
		log.Fatal().Err(err).Msg("automigrate failed")
	}

	rdb, err := redis.Open(cfg.RedisURL)
	if err != nil {
		log.Fatal().Err(err).Msg("redis open failed")
	}
	defer rdb.Close()

	// Repositories.
	userRepo := postgres.NewUserRepository(gormDB)
	productRepo := postgres.NewProductRepository(gormDB)
	locationRepo := postgres.NewLocationRepository(gormDB)
	inventoryRepo := postgres.NewInventoryRepository(gormDB)
	movementRepo := postgres.NewMovementRepository(gormDB)

	// Services.
	authSvc := service.NewAuthService(userRepo, cfg, log)
	productSvc := service.NewProductService(productRepo)
	locationSvc := service.NewLocationService(locationRepo)
	inventorySvc := service.NewInventoryService(inventoryRepo, productRepo, locationRepo, movementRepo, log)

	// Handlers.
	authH := handler.NewAuthHandler(authSvc, log)
	productH := handler.NewProductHandler(productSvc, log)
	locationH := handler.NewLocationHandler(locationSvc, log)
	inventoryH := handler.NewInventoryHandler(inventorySvc, log)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(log))
	r.Use(middleware.Recover(log))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := gormDB.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_error"})
			return
		}
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unreachable"})
			return
		}
		if err := rdb.Ping(c.Request.Context()).Err(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "redis_unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1")

	// Public.
	api.POST("/auth/login", authH.Login)
	api.POST("/auth/refresh", authH.Refresh)
	api.POST("/auth/logout", authH.Logout)

	// Authenticated.
	authed := api.Group("")
	authed.Use(middleware.Auth(authSvc.JWT(), log))
	{
		authed.GET("/me", authH.Me)

		// Products.
		authed.GET("/products", productH.List)
		authed.POST("/products", productH.Create)
		authed.GET("/products/:id", productH.Get)
		authed.PUT("/products/:id", productH.Update)
		authed.DELETE("/products/:id", productH.Delete)

		// Locations.
		authed.GET("/locations", locationH.List)
		authed.POST("/locations", locationH.Create)
		authed.GET("/locations/:id", locationH.Get)
		authed.PUT("/locations/:id", locationH.Update)
		authed.DELETE("/locations/:id", locationH.Delete)

		// Inventory.
		authed.GET("/inventory", inventoryH.List)
		authed.GET("/inventory/summary", inventoryH.Summary)
		authed.POST("/inventory/adjustments", inventoryH.Adjust)
		authed.POST("/inventory/transfers", inventoryH.Transfer)
		authed.GET("/inventory/movements", inventoryH.Movements)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("api listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

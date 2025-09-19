package main

import (
	"fmt"
	"log"

	"github.com/Illuminateee/auth-go.git/internal/config"
	httpDelivery "github.com/Illuminateee/auth-go.git/internal/delivery/http"
	"github.com/Illuminateee/auth-go.git/internal/delivery/http/handler"
	"github.com/Illuminateee/auth-go.git/internal/infrastructure/database"
	"github.com/Illuminateee/auth-go.git/internal/infrastructure/jwt"
	"github.com/Illuminateee/auth-go.git/internal/infrastructure/redis"
	"github.com/Illuminateee/auth-go.git/internal/usecase"
	redisClient "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// App holds application dependencies
type App struct {
	config      *config.Config
	db          *gorm.DB
	redisClient *redisClient.Client
	router      *httpDelivery.Router
}

// NewApp creates a new application instance
func NewApp() (*App, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize database connection
	dbConfig := &database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	}

	db, err := database.NewConnection(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Run auto migration
	if err := database.AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to run database migration: %w", err)
	}

	// Initialize Redis client
	redisConfig := &redis.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	rdb, err := redis.NewClient(redisConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// Initialize JWT service
	jwtConfig := &jwt.Config{
		SecretKey:            cfg.JWT.SecretKey,
		AccessTokenDuration:  cfg.JWT.AccessTokenDuration,
		RefreshTokenDuration: cfg.JWT.RefreshTokenDuration,
	}
	jwtSvc := jwt.NewService(jwtConfig)

	// Initialize repositories
	userRepo := database.NewUserRepository(db)
	tokenRepo := redis.NewTokenRepository(rdb)

	// Initialize use cases
	authUsecase := usecase.NewAuthUsecase(userRepo, tokenRepo, jwtSvc)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUsecase)

	// Initialize router
	router := httpDelivery.NewRouter(
		authHandler,
		jwtSvc,
		cfg.RateLimit.Requests,
		cfg.RateLimit.Window,
	)

	return &App{
		config:      cfg,
		db:          db,
		redisClient: rdb,
		router:      router,
	}, nil
}

// Run starts the application
func (a *App) Run() error {
	// Setup routes
	engine := a.router.SetupRoutes()

	// Start server
	address := fmt.Sprintf(":%s", a.config.App.Port)
	log.Printf("Starting server on %s", address)
	log.Printf("Environment: %s", a.config.App.Env)

	return engine.Run(address)
}

// Cleanup closes all connections
func (a *App) Cleanup() {
	if a.db != nil {
		// Get the underlying sql.DB instance and close it
		if sqlDB, err := a.db.DB(); err == nil {
			sqlDB.Close()
		}
	}
	if a.redisClient != nil {
		a.redisClient.Close()
	}
}

func main() {
	// Create application
	app, err := NewApp()
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	// Setup cleanup
	defer app.Cleanup()

	// Run application
	if err := app.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}

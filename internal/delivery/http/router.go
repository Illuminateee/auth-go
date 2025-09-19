package http

import (
	"time"

	"github.com/Illuminateee/auth-go.git/internal/delivery/http/handler"
	"github.com/Illuminateee/auth-go.git/internal/delivery/http/middleware"
	"github.com/Illuminateee/auth-go.git/internal/infrastructure/jwt"
	"github.com/gin-gonic/gin"
)

// Router holds all route handlers and middleware
type Router struct {
	authHandler *handler.AuthHandler
	jwtSvc      *jwt.Service
	rateLimiter *middleware.RateLimiter
}

// NewRouter creates a new router
func NewRouter(
	authHandler *handler.AuthHandler,
	jwtSvc *jwt.Service,
	requests int,
	window time.Duration,
) *Router {
	return &Router{
		authHandler: authHandler,
		jwtSvc:      jwtSvc,
		rateLimiter: middleware.NewRateLimiter(requests, window),
	}
}

// SetupRoutes configures all routes
func (r *Router) SetupRoutes() *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create Gin engine
	engine := gin.New()

	// Add middleware
	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())
	engine.Use(r.rateLimiter.RateLimitMiddleware())

	// CORS middleware
	engine.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
		})
	})

	// API v1 routes
	v1 := engine.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/signup", r.authHandler.Signup)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)
			auth.POST("/logout", r.authHandler.Logout)
		}

		// User routes (protected)
		user := v1.Group("/user")
		user.Use(middleware.AuthMiddleware(r.jwtSvc))
		{
			user.GET("/profile", r.authHandler.GetProfile)
		}
	}

	return engine
}

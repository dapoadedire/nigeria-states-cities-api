package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dapoadedire/nigeria-states-cities-api/internal/store"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	_ "github.com/dapoadedire/nigeria-states-cities-api/docs"
)

type application struct {
	config config
	logger *zap.SugaredLogger
	store  store.Storage
}

type config struct {
	addr         string
	env          string
	readTimeout  time.Duration
	writeTimeout time.Duration
	idleTimeout  time.Duration
	db           dbConfig
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  time.Duration
}

func (app *application) mount() *gin.Engine {
	// Set Gin mode based on environment
	if app.config.env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Use Gin's built-in recovery middleware
	r.Use(gin.Recovery())

	// Use custom logger middleware
	r.Use(app.ginLogger())

	// CORS middleware - Allow all origins for public API
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Accept", "Content-Type"}
	corsConfig.ExposeHeaders = []string{"Content-Type"}
	corsConfig.AllowCredentials = false
	corsConfig.MaxAge = 300 * time.Second
	r.Use(cors.New(corsConfig))

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// Heartbeat endpoint
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
			"status":  "healthy",
		})
	})

	// API group
	api := r.Group("/api")
	{
		// Health check
		api.GET("/health", app.healthCheckHandler)

		// Metadata endpoint
		api.GET("/metadata", app.getMetadataHandler)

		// Admin endpoints
		admin := api.Group("/admin")
		{
			// Refresh data from GitHub
			admin.POST("/sync", app.refreshDataHandler)
		}

		// States endpoints
		states := api.Group("/states")
		{
			states.GET("", app.getStatesHandler)
			states.GET("/:id", app.getStateByIDHandler)
			states.GET("/:id/cities", app.getStateCitiesHandler)
		}

		// Cities endpoints
		cities := api.Group("/cities")
		{
			cities.GET("", app.getAllCitiesHandler)
			cities.GET("/:id", app.getCityByIDHandler)
		}
	}

	// Handle 404 errors
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Not found",
			Message: "The requested endpoint does not exist",
		})
	})

	return r
}

func (app *application) run(router *gin.Engine) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      router,
		WriteTimeout: app.config.writeTimeout,
		ReadTimeout:  app.config.readTimeout,
		IdleTimeout:  app.config.idleTimeout,
	}

	// Create a channel to listen for shutdown signals
	shutdown := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		app.logger.Infow("server has started", "addr", app.config.addr, "env", app.config.env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			shutdown <- err
		}
	}()

	// Create a channel to listen for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block until we receive a signal or an error
	select {
	case err := <-shutdown:
		return err
	case sig := <-quit:
		app.logger.Infow("shutting down server", "signal", sig.String())

		// Create a context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Attempt graceful shutdown
		if err := srv.Shutdown(ctx); err != nil {
			app.logger.Errorw("server forced to shutdown", "error", err)
			return err
		}

		app.logger.Info("server stopped gracefully")
		return nil
	}
}

// ginLogger returns a gin middleware for logging using zap
func (app *application) ginLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)

		app.logger.Infow("request",
			"status", c.Writer.Status(),
			"method", c.Request.Method,
			"path", path,
			"query", query,
			"ip", c.ClientIP(),
			"user-agent", c.Request.UserAgent(),
			"latency", latency,
			"errors", c.Errors.ByType(gin.ErrorTypePrivate).String(),
		)
	}
}

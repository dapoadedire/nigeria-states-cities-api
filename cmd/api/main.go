package main

import (
	"time"

	"github.com/dapoadedire/nigeria-states-cities-api/internal/db"
	"github.com/dapoadedire/nigeria-states-cities-api/internal/env"
	"github.com/dapoadedire/nigeria-states-cities-api/internal/store"
	"github.com/dapoadedire/nigeria-states-cities-api/migrations"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// @title Nigeria States & Cities API
// @version 1.0
// @description A RESTful API providing Nigerian states and cities data with coordinates
// @termsOfService https://github.com/dapoadedire/nigeria-states-cities-api

// @contact.name API Support
// @contact.url https://github.com/dapoadedire/nigeria-states-cities-api/issues
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api
// @schemes http https

func main() {
	// Logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()
	if err := godotenv.Load(".env"); err != nil {
		logger.Warnw("error loading .env file", "error", err)
	}

	cfg := loadConfig()

	// Database
	database, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime, logger)
	if err != nil {
		logger.Fatalw("failed to connect to database", "error", err)
	}
	defer database.Close()

	// Run database migrations
	if err := db.MigrateFS(database, migrations.FS, "."); err != nil {
		logger.Fatalw("failed to run migrations", "error", err)
	}
	logger.Info("database migrations completed successfully")
	store := store.NewStorage(database)

	app := &application{
		config: cfg,
		logger: logger,
		store:  store,
	}

	router := app.mount()
	if err := app.run(router); err != nil {
		logger.Fatal("server error", "error", err)
	}
}

func loadConfig() config {

	return config{
		addr:         env.GetEnv("ADDR", ":8080"),
		env:          env.GetEnv("GO_ENV", "development"),
		readTimeout:  env.GetEnvDuration("READ_TIMEOUT", 5*time.Second),
		writeTimeout: env.GetEnvDuration("WRITE_TIMEOUT", 10*time.Second),
		idleTimeout:  env.GetEnvDuration("IDLE_TIMEOUT", 120*time.Second),
		db: dbConfig{
			addr:         env.GetEnv("DB_ADDR", "postgres://postgres:postgres@localhost:5432/nigeria_states_cities_db?sslmode=disable"),
			maxOpenConns: env.GetEnvInt("DB_MAX_OPEN_CONNS", 25),
			maxIdleConns: env.GetEnvInt("DB_MAX_IDLE_CONNS", 25),
			maxIdleTime:  env.GetEnvDuration("DB_MAX_IDLE_TIME", 15*time.Minute),
		},
	}
}

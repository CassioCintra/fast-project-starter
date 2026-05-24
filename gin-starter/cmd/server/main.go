package main

import (
	"log"

	"github.com/example/app/internal/config"
	"github.com/example/app/internal/handler"
	"github.com/example/app/internal/middleware"
	"github.com/gin-gonic/gin"

	// golang-migrate pgx/v5 driver — required for database migrations
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg := config.Load()

	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	v1 := r.Group("/api/v1")
	{
		handler.RegisterHealthRoutes(v1)
	}

	log.Printf("starting server on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

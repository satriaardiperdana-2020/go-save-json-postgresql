package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/api"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/config"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/handler"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/store"
)

func main() {
	// Load configuration from YAML file
	cfg, err := config.Load("config-development.yml")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}
	log.Println("Database URL:", cfg.Database.URL)

	// Connect to PostgreSQL database
	pool, err := store.NewConnection(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// Initialize store with queries
	st := store.NewStore(pool)

	// Initialize all handlers
	transactionOrderHandler := &handler.TransactionOrderHandler{
		Store: st,
	}

	// Combine handlers into a single server that implements the strict interface
	server := &handler.Server{
		Store:            st,
		TransactionOrder: transactionOrderHandler,
	}

	// Create Echo instance
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// CORS configuration
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// API v1 group
	apiGroup := e.Group("/api/v1")

	// Register strict handler from oapi-codegen
	strictHandler := api.NewStrictHandler(server, nil)
	api.RegisterHandlers(apiGroup, strictHandler)

	// Start server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	log.Fatal(e.Start(":" + cfg.Server.Port))
}

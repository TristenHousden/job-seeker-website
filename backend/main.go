package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/auth"
	"job-seeker-api/internal/db"
	"job-seeker-api/internal/embedding"
	"job-seeker-api/internal/geocoding"
	"job-seeker-api/internal/handlers"
	"job-seeker-api/internal/store"

	"github.com/gin-gonic/gin"
)

const defaultPort = "8080"

func newRouter(srv *handlers.Server, authSvc *auth.Service) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/api", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Job Seeker API",
			"version": "1.0.0",
		})
	})

	authMW := auth.Middleware(authSvc)
	api.RegisterHandlersWithOptions(router, srv, api.GinServerOptions{
		Middlewares: []api.MiddlewareFunc{
			func(c *gin.Context) { authMW(c) },
		},
	})

	return router
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	ctx := context.Background()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is required")
	}
	pool, err := db.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	authSvc, err := auth.New(pool)
	if err != nil {
		log.Fatalf("auth: %v", err)
	}

	embed, err := embedding.NewFromEnv()
	if err != nil {
		log.Fatalf("embedding: %v", err)
	}
	geoAPIKey := os.Getenv("GEOAPIFY_API_KEY")
	if geoAPIKey == "" {
		log.Println("WARN: GEOAPIFY_API_KEY not set — geocoding will fail")
	} else {
		log.Printf("geocoding configured (key length: %d chars)", len(geoAPIKey))
	}
	geo := geocoding.New(geoAPIKey)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	st := store.New(pool)
	srv := handlers.NewServer(st, authSvc, embed, geo, uploadDir)
	router := newRouter(srv, authSvc)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

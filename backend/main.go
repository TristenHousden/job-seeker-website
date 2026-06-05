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

func newRouter(srv *handlers.Server, authSvc *auth.Service, uploadDir string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/api", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Job Seeker API",
			"version": "1.0.0",
		})
	})

	router.Static("/uploads/resumes", uploadDir)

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

	embed := embedding.New(
		os.Getenv("EMBEDDING_BASE_URL"),
		os.Getenv("EMBEDDING_MODEL"),
		os.Getenv("EMBEDDING_API_KEY"),
	)
	geo := geocoding.New(os.Getenv("GEOAPIFY_API_KEY"))

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	st := store.New(pool)
	srv := handlers.NewServer(st, authSvc, embed, geo, uploadDir)
	router := newRouter(srv, authSvc, uploadDir)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

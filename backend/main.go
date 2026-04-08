package main

import (
	"fmt"
	"log"
	"os"

	"job-seeker-api/internal/api"
	"job-seeker-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	router := newRouter()
	api.RegisterHandlers(router, handlers.NewServer())

	addr := fmt.Sprintf(":%s", port)
	log.Printf("starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func newRouter() *gin.Engine {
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

	return router
}

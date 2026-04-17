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


func newRouter() *gin.Engine {
	// creates the router
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// api endpoint
	router.GET("/api", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Job Seeker API",
			"version": "1.0.0",
		})
	})

	return router
}


func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// creates the router object
	router := newRouter()


	// codegenned handlers are registered here
	api.RegisterHandlers(router, handlers.NewServer())


	// print the server address
	addr := fmt.Sprintf(":%s", port)
	log.Printf("starting server on %s", addr)

	// run the server
	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

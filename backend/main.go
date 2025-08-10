package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Set Gin mode based on environment
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()

	// Custom logger middleware with colors
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		reset := color.New(color.Reset).SprintFunc()
		return fmt.Sprintf("[GIN] %v | %s %3d %s | %13v | %15s | %s %-7s %s %#v\n%s",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			getStatusColor(param.StatusCode), param.StatusCode, reset(),
			param.Latency,
			param.ClientIP,
			getMethodColor(param.Method), param.Method, reset(),
			param.Path,
			param.ErrorMessage,
		)
	}))

	// Recovery middleware
	r.Use(gin.Recovery())

	// CORS - updated to allow requests from the Next.js dev server on port 8082
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8082", "http://localhost:3000"}, // Support both ports
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API routes group
	api := r.Group("/api")
	{
		api.GET("/hello", handleHello)
		api.GET("/status", handleStatus)
		api.POST("/echo", handleEcho)
	}

	// Health check endpoint (for the run script health checks)
	r.GET("/health", handleHealth)

	// Root endpoint
	r.GET("/", handleRoot)

	// Create HTTP server
	srv := &http.Server{
		Addr:           ":8081",
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		log.Printf("🚀 Golang Gin server starting on http://localhost:8081")
		log.Printf("📊 Health check available at: http://localhost:8081/health")
		log.Printf("🔌 API endpoints available at: http://localhost:8081/api/*")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🔄 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("❌ Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited cleanly")
}

// Handler functions
func handleHello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message":   "Hello from Golang Gin! 👋",
		"timestamp": time.Now().Format(time.RFC3339),
		"endpoint":  "/api/hello",
	})
}

func handleStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "golang-api",
		"version":   "1.0.0",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime":    time.Since(startTime).String(),
	})
}

func handleEcho(c *gin.Context) {
	var requestBody map[string]interface{}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid JSON",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"echo":      requestBody,
		"timestamp": time.Now().Format(time.RFC3339),
		"method":    c.Request.Method,
	})
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "golang-api",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func handleRoot(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "🚀 Golang Gin backend is running",
		"version": "1.0.0",
		"endpoints": []string{
			"GET  /health",
			"GET  /api/hello",
			"GET  /api/status",
			"POST /api/echo",
		},
		"docs": "Visit /api/* for API endpoints",
	})
}

// Helper functions for colored logging
var (
	statusColor = map[int]func(a ...interface{}) string{
		200: color.New(color.FgGreen).SprintFunc(),
		300: color.New(color.FgCyan).SprintFunc(),
		400: color.New(color.FgYellow).SprintFunc(),
	}
	methodColor = map[string]func(a ...interface{}) string{
		"GET":     color.New(color.FgBlue).SprintFunc(),
		"POST":    color.New(color.FgCyan).SprintFunc(),
		"PUT":     color.New(color.FgYellow).SprintFunc(),
		"DELETE":  color.New(color.FgRed).SprintFunc(),
		"PATCH":   color.New(color.FgGreen).SprintFunc(),
		"HEAD":    color.New(color.FgMagenta).SprintFunc(),
		"OPTIONS": color.New(color.FgWhite).SprintFunc(),
	}
)

func getStatusColor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return statusColor[200](code)
	case code >= 300 && code < 400:
		return statusColor[300](code)
	case code >= 400 && code < 500:
		return statusColor[400](code)
	default:
		return color.New(color.FgRed).Sprint(code)
	}
}

func getMethodColor(method string) string {
	if colorFunc, exists := methodColor[method]; exists {
		return colorFunc(method)
	}
	return color.New(color.Reset).Sprint(method)
}

var startTime = time.Now()

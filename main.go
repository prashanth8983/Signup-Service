package main

import (
	"net/http"
	"os"

	"signup-service/pkg/configs/mongo"
	"signup-service/pkg/configs/supabase"
	"signup-service/pkg/consts"
	"signup-service/pkg/dto/common"
	m_user "signup-service/pkg/models/user/m_user"
	auth_route "signup-service/pkg/routes/auth"
	"signup-service/pkg/services/utils/logger"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	defer handlePanic()

	// Load .env file
	if err := godotenv.Load(); err != nil {
		logger.Info("No .env file found, using environment variables")
	}

	r := gin.New()

	// Request ID middleware
	r.Use(requestid.New(
		requestid.WithGenerator(func() string {
			return "-"
		}),
		requestid.WithCustomHeaderStrKey("correlationId"),
	))

	// Recovery middleware
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		httpResp := common.HttpErrorResponse{
			Error: consts.ERROR_SERVER,
			Status: common.StatusResponse{
				Msg:   consts.DEFAULT,
				Error: true,
			},
		}
		if a := recover(); a != nil {
			logger.Error("Panic recovery: " + a.(string))
		}
		c.JSON(http.StatusInternalServerError, httpResp)
	}))

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "APINotFound",
			"message": "Invalid request",
		})
	})

	// Connect databases
	mongo.Connect()
	supabase.Init()

	// Initialize collections
	m_user.SetCollection(mongo.GetCollection(m_user.COLLECTION, m_user.DATABASE))

	// Register routes
	auth_route.Route(r)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "signup-service",
		})
	})

	// Start HTTP server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8000"
	}

	logger.Info("Starting signup-service on port " + port)
	r.Run(":" + port)
}

func handlePanic() {
	if a := recover(); a != nil {
		logger.Error("Failed to start server: " + a.(string))
	}
}

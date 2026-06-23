package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/baguesputra/enterprise-auth-service-go/internal/database"

	"github.com/baguesputra/enterprise-auth-service-go/internal/handlers"

	"fmt"

	"github.com/baguesputra/enterprise-auth-service-go/configs"
)

func main() {

	configs.Load()
	fmt.Println(configs.AppConfig.DBHost)

	database.Connect()

	database.ConnectRedis()

	r := gin.Default()

	authHandler := handlers.NewAuthHandler()

	r.POST(
		"/api/v1/auth/register",
		authHandler.Register,
	)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "connected",
			"redis":    "connected",
		})
	})


	r.Run(":" + configs.AppConfig.AppPort)
}
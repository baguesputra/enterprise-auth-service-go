package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/baguesputra/enterprise-auth-service-go/internal/database"
)

func main() {

	database.Connect()
	database.ConnectRedis()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "connected",
		})
	})

	r.Run(":8080")
}
package main

import (
	"hmel-backend/database"
	"hmel-backend/models"

	"github.com/gin-gonic/gin"
)

func main() {

	database.ConnectDB()

	database.DB.AutoMigrate(
		&models.User{},
	)

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "HMEL Backend Running",
		})
	})

	r.Run(":8080")
}
package main

import (
	"log"

	"github.com/gin-gonic/gin"  
)

func main() {
	
	const projectID = "obs-chatbot"

	initDB()
	defer db.Close()

	router := gin.Default()

	api := router.Group("/api")
	{
		api.POST("/login", handleLogin)

		authorized := api.Group("/")
		authorized.Use(AuthMiddleware())
		{
			
			authorized.POST("/query", handleQuery(projectID))
		}
	}

	router.StaticFile("/", "./../frontend/index.html")
	router.StaticFile("/login", "./../frontend/login.html")
	router.NoRoute(func(c *gin.Context) {
		c.File("./../frontend/index.html")
	})

	log.Println("Sunucu 8081 portunda başlatıldı...")
	router.Run(":8081")
}
package main

import (
	"log"
	"todo-api/internal/config"
	"todo-api/internal/database"
	"todo-api/internal/handlers"
	"todo-api/internal/middleware"
	"todo-api/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration\n", err)
	}
	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect database\n", err)
	}

	defer pool.Close()

	router := gin.Default()
	_ = router.SetTrustedProxies(nil)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200,
			gin.H{
				"message":  "App is running well",
				"status":   "success",
				"database": "connected",
			},
		)
	})

	routes.Setup(router, pool, cfg)

	router.GET("/protected-test", middleware.AuthMiddleware(cfg), handlers.TestProtectedHander())

	err = router.Run(":" + cfg.Port)
	if err != nil {
		log.Fatal()
	}
}

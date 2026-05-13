package routes

import (
	"todo-api/internal/config"
	"todo-api/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func AuthRoutes(rg *gin.RouterGroup, pool *pgxpool.Pool, cfg *config.Config) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", handlers.CreateUserHandler(pool))
		auth.POST("/login", handlers.LoginHandler(pool, cfg))
	}

}

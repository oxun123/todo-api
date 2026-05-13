package routes

import (
	"todo-api/internal/config"
	"todo-api/internal/handlers"
	"todo-api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func UserRoutes(rg *gin.RouterGroup, pool *pgxpool.Pool, cfg *config.Config) {
	protected := rg.Group("/user")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.PUT("", handlers.UpdateUserHandler(pool))
		protected.DELETE("", handlers.DeleteUserHandler(pool))
		protected.GET("/all", handlers.GetAllUserHandler(pool))
		protected.GET("", handlers.GetUserByEmailHandler(pool))
	}
}

package routes

import (
	"todo-api/internal/config"
	"todo-api/internal/handlers"
	"todo-api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TodoRoutes(rg *gin.RouterGroup, pool *pgxpool.Pool, cfg *config.Config) {
	protected := rg.Group("/todos")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.POST("", handlers.CreateTodoHandler(pool))
		protected.GET("", handlers.GetTodosHandler(pool))
		protected.GET("/:id", handlers.GetTodoById(pool))
		protected.PUT("/:id", handlers.UpdateTodoHandler(pool))
		protected.DELETE("/:id", handlers.DeleteTodoHandler(pool))
	}
}

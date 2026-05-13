package routes

import (
	"todo-api/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(router *gin.Engine, pool *pgxpool.Pool, cfg *config.Config) {
	v1 := router.Group("/api")
	AuthRoutes(v1, pool, cfg)
	TodoRoutes(v1, pool, cfg)
	UserRoutes(v1, pool, cfg)
}

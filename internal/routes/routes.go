package routes

import (
	"kot-software/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Register(r *gin.Engine, db *pgxpool.Pool) {
	r.GET("/health", handlers.Health(db))

	_ = r.Group("/api/v1") // feature routes are added here in later steps
}

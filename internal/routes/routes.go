package routes

import (
	"kot-software/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * Register attaches every route to the router.
 */
func Register(r *gin.Engine, db *pgxpool.Pool) {
	r.GET("/health", handlers.Health(db))

	/**
	 * Feature routes are added here in later steps.
	 */
	_ = r.Group("/api/v1")
}

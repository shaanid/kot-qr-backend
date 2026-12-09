package routes

import (
	"kot-software/internal/auth"
	"kot-software/internal/handlers"
	"kot-software/internal/middleware"
	"kot-software/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * Register attaches every route to the router.
 */
func Register(r *gin.Engine, db *pgxpool.Pool, tokens *auth.Tokens) {
	users := repository.NewUserRepository(db)
	authHandler := handlers.NewAuthHandler(users, tokens)

	r.GET("/health", handlers.Health(db))

	api := r.Group("/api/v1")

	/**
	 * Public routes: no token needed.
	 */
	api.POST("/auth/login", authHandler.Login)

	/**
	 * Routes for any logged-in user.
	 */
	private := api.Group("", middleware.Auth(tokens, users))
	private.GET("/auth/me", authHandler.Me)
	private.POST("/auth/change-password", authHandler.ChangePassword)

	/**
	 * Role-only groups are added in later steps, for example:
	 * admin := private.Group("/admin", middleware.RequireRole("admin"))
	 */
}

package routes

import (
	authhandler "kot-qr-backend/internal/handlers/auth"
	healthhandler "kot-qr-backend/internal/handlers/health"
	"kot-qr-backend/internal/middleware"
	"kot-qr-backend/internal/platform/token"
	authrepo "kot-qr-backend/internal/repository/auth"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * Register attaches every route to the router.
 */
func Register(r *gin.Engine, db *pgxpool.Pool, tokens *token.Manager) {
	users := authrepo.NewAuthRepository(db)
	authHandler := authhandler.NewAuthHandler(users, tokens)

	r.GET("/health", healthhandler.Health(db))

	api := r.Group("/api/v1")

	/**
	 * Public routes: no token needed.
	 */
	api.POST("/auth/login", authHandler.Login)

	/**
	 * Routes for any logged-in user.
	 */
	private := api.Group("", middleware.Auth(tokens, users))
	private.GET("/auth/user", authHandler.AuthUser)
	private.POST("/auth/change-password", authHandler.ChangePassword)
}

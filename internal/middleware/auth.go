package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"kot-qr-backend/internal/models"
	"kot-qr-backend/internal/platform/token"

	"github.com/gin-gonic/gin"
)

/**
 * userKey is where Auth stores the logged-in user in the request context.
 */
const userKey = "user"

/**
 * UserFinder loads a user by id. authrepo.AuthRepository satisfies it;
 * taking an interface keeps middleware from importing the repository package
 * (the auth handler imports middleware for CurrentUser).
 */
type UserFinder interface {
	FindByID(ctx context.Context, id int64) (*models.User, error)
}

/**
 * Auth only lets a request through when it has a valid token
 * ("Authorization: Bearer <token>") for an active user.
 * The user is reloaded from the database, so a deactivated user
 * is blocked at once, not only when the token expires.
 */
func Auth(tokens *token.Manager, users UserFinder) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			abort(c, http.StatusUnauthorized, "missing token")
			return
		}

		userID, err := tokens.Parse(token)
		if err != nil {
			abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		user, err := users.FindByID(c.Request.Context(), userID)
		if err != nil || !user.IsActive {
			abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		c.Set(userKey, user)
		c.Next()
	}
}

/**
 * RequireRole only lets the request through when the user has one of the roles.
 * Use it after Auth, e.g. RequireRole("admin").
 */
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, CurrentUser(c).Role) {
			abort(c, http.StatusForbidden, "you do not have permission")
			return
		}
		c.Next()
	}
}

/**
 * CurrentUser returns the user that Auth stored for this request.
 */
func CurrentUser(c *gin.Context) *models.User {
	return c.MustGet(userKey).(*models.User)
}

/**
 * abort stops the request with a JSON error.
 */
func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

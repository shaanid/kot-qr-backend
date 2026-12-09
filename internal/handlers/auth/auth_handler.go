package auth

import (
	"errors"
	"net/http"
	"strings"

	"kot-software/internal/middleware"
	"kot-software/internal/platform/token"
	authrepo "kot-software/internal/repository/auth"
	"kot-software/internal/shared"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

/**
 * dummyHash is compared against when the email does not exist, so a wrong
 * email takes as long as a wrong password and cannot be told apart.
 */
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

/**
 * AuthHandler handles login, the current user and password changes.
 */
type AuthHandler struct {
	users  *authrepo.AuthRepository
	tokens *token.Manager
}

/**
 * NewAuthHandler creates an AuthHandler.
 */
func NewAuthHandler(users *authrepo.AuthRepository, tokens *token.Manager) *AuthHandler {
	return &AuthHandler{users: users, tokens: tokens}
}

/**
 * loginRequest is the body of POST /auth/login.
 */
type loginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

/**
 * changePasswordRequest is the body of POST /auth/change-password.
 */
type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password"     binding:"required,min=8,max=72"`
}

/**
 * Login checks the email and password and returns a token.
 * Wrong email, wrong password and inactive user all give the same error.
 */
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	user, err := h.users.FindByEmail(c.Request.Context(), strings.TrimSpace(req.Email))
	if errors.Is(err, shared.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		shared.ServerError(c, err)
		return
	}

	passwordErr := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if passwordErr != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, expires, err := h.tokens.Issue(user.ID, user.Role)
	if err != nil {
		shared.ServerError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": expires,
		"user":       user,
	})
}

/**
 * Me returns the logged-in user.
 */
func (h *AuthHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": middleware.CurrentUser(c)})
}

/**
 * ChangePassword checks the current password, then saves the new one.
 */
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current_password and new_password (8-72 characters) are required"})
		return
	}

	user := middleware.CurrentUser(c)

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current password is incorrect"})
		return
	}
	if req.NewPassword == req.CurrentPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "new password must be different from the current one"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		shared.ServerError(c, err)
		return
	}
	if err := h.users.UpdatePassword(c.Request.Context(), user.ID, string(hash)); err != nil {
		shared.ServerError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed"})
}

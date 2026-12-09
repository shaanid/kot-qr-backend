package auth

/**
 * LoginRequest is the body of POST /auth/login.
 */
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

/**
 * ChangePasswordRequest is the body of POST /auth/change-password.
 */
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password"     binding:"required,min=8,max=72"`
}

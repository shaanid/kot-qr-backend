package models

import "time"

/**
 * User is a staff account (admin, kitchen or staff).
 * PasswordHash is never sent in JSON.
 */
type User struct {
	ID           int64     `json:"id"`
	RoleID       int64     `json:"role_id"`
	Role         string    `json:"role"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

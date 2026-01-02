package models

import (
	"time"
)

// User represents a user in the system.
type User struct {
	ID          int       `json:"id"`
	Email       string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
}

// UserRole defines the roles a user can have.
type UserRole string

const (
	Member     UserRole = "Member"
	Supervisor UserRole = "Supervisor"
	Moderator  UserRole = "Moderator"
	Accountant UserRole = "Accountant"
)
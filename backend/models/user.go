package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// User represents a registered PulseVote workspace user stored in MongoDB.
// PasswordHash and GoogleID are excluded from JSON serialization.
type User struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	FullName      string        `bson:"fullName" json:"fullName"`
	WorkspaceName string        `bson:"workspaceName" json:"workspaceName"`
	Email         string        `bson:"email" json:"email"`
	PasswordHash  string        `bson:"passwordHash,omitempty" json:"-"`
	GoogleID      string        `bson:"googleId,omitempty" json:"-"`
	AuthProvider  string        `bson:"authProvider" json:"authProvider"`
	EmailVerified bool          `bson:"emailVerified" json:"emailVerified"`
	AvatarURL     string        `bson:"avatarUrl,omitempty" json:"avatarUrl,omitempty"`
	Role          string        `bson:"role" json:"role"`
	CreatedAt     time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt     time.Time     `bson:"updatedAt" json:"updatedAt"`
}

// UserResponse defines the safe public user profile returned by auth endpoints.
type UserResponse struct {
	ID            string    `json:"id"`
	FullName      string    `json:"fullName"`
	WorkspaceName string    `json:"workspaceName"`
	Email         string    `json:"email"`
	AuthProvider  string    `json:"authProvider"`
	EmailVerified bool      `json:"emailVerified"`
	AvatarURL     string    `json:"avatarUrl,omitempty"`
	Role          string    `json:"role"`
	CreatedAt     time.Time `json:"createdAt"`
}

// ToResponse converts an internal User entity into a safe API DTO without sensitive fields.
func (u *User) ToResponse() UserResponse {
	provider := u.AuthProvider
	if provider == "" {
		provider = "local"
	}
	return UserResponse{
		ID:            u.ID.Hex(),
		FullName:      u.FullName,
		WorkspaceName: u.WorkspaceName,
		Email:         u.Email,
		AuthProvider:  provider,
		EmailVerified: u.EmailVerified,
		AvatarURL:     u.AvatarURL,
		Role:          u.Role,
		CreatedAt:     u.CreatedAt,
	}
}

// RegisterRequest holds validated payload fields for POST /api/v1/auth/register.
type RegisterRequest struct {
	FullName      string `json:"fullName"`
	WorkspaceName string `json:"workspaceName"`
	Email         string `json:"email"`
	Password      string `json:"password"`
}

// LoginRequest holds validated payload fields for POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

package users

import (
	"time"

	"github.com/google/uuid"
)

// Profile is the public user representation (no password hash).
type Profile struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateInput holds data for creating a user.
type CreateInput struct {
	Email    string
	Password string
	Roles    []string
}

// UpdateInput holds optional fields for updating a user.
type UpdateInput struct {
	Email    *string
	Password *string
	Roles    *[]string
}

// ListParams controls user listing pagination.
type ListParams struct {
	Limit  int
	Offset int
}

// ListResult is a paginated list of users.
type ListResult struct {
	Users  []Profile `json:"users"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

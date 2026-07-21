package authn

import (
	"time"

	"github.com/google/uuid"
)

// User represents a registered identity account.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

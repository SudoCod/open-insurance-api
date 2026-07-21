package authn

import (
	"context"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

// AccessLoader loads RBAC data for a user at login time.
type AccessLoader interface {
	LoadUserAccess(ctx context.Context, userID uuid.UUID) (*permissions.Access, error)
}

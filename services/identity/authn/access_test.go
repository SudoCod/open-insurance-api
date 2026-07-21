package authn_test

import (
	"context"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

type mockAccessLoader struct {
	access *permissions.Access
	err    error
}

func (m *mockAccessLoader) LoadUserAccess(_ context.Context, _ uuid.UUID) (*permissions.Access, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.access != nil {
		return m.access, nil
	}
	return &permissions.Access{
		Roles:       []string{permissions.RoleSuperAdmin},
		Permissions: []string{permissions.WildcardPermission},
		SuperAdmin:  true,
	}, nil
}

package authz_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/services/identity/authz"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

func TestEngineSuperAdminAllowed(t *testing.T) {
	engine := authz.NewEngine()
	subject := authz.Subject{
		UserID:      uuid.New(),
		SuperAdmin:  true,
		Permissions: []string{permissions.WildcardPermission},
	}

	if !engine.Allowed(subject, authz.Request{Permission: permissions.UsersDelete}) {
		t.Fatal("expected super admin to be allowed")
	}
}

func TestEngineRBACPermissionRequired(t *testing.T) {
	engine := authz.NewEngine()
	subject := authz.Subject{
		UserID:      uuid.New(),
		Permissions: []string{permissions.UsersRead},
	}

	if engine.Allowed(subject, authz.Request{Permission: permissions.UsersDelete}) {
		t.Fatal("expected missing permission to be denied")
	}
	if !engine.Allowed(subject, authz.Request{Permission: permissions.UsersRead}) {
		t.Fatal("expected granted permission to be allowed")
	}
}

func TestEngineABACDenyPolicy(t *testing.T) {
	engine := authz.NewEngine()
	userID := uuid.New()
	subject := authz.Subject{
		UserID:      userID,
		Permissions: []string{permissions.UsersRead},
	}

	req := authz.Request{
		Permission: permissions.UsersRead,
		Resource:   map[string]string{"owner_id": userID.String()},
		DenyPolicies: []map[string]any{
			{"resource.owner_id": ""},
		},
	}

	if !engine.Allowed(subject, req) {
		t.Fatal("expected access without matching deny policy")
	}

	req.DenyPolicies = []map[string]any{
		{"resource.owner_id": userID.String()},
	}

	if engine.Allowed(subject, req) {
		t.Fatal("expected ABAC deny policy to block access")
	}
}

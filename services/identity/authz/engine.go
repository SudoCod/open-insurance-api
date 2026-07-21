package authz

import (
	"encoding/json"
	"slices"

	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

// Request describes an authorization check with optional ABAC resource attributes.
type Request struct {
	Permission      string
	Resource        map[string]string
	DenyPolicies    []map[string]any
}

// Engine evaluates RBAC permissions with ABAC deny policy support.
type Engine struct{}

// NewEngine constructs an authorization engine.
func NewEngine() *Engine {
	return &Engine{}
}

// Allowed reports whether the subject may perform the requested action.
func (e *Engine) Allowed(subject Subject, req Request) bool {
	if subject.SuperAdmin || hasPermission(subject.Permissions, permissions.WildcardPermission) {
		return !e.deniedByABAC(subject, req)
	}

	if req.Permission != "" && !hasPermission(subject.Permissions, req.Permission) {
		return false
	}

	return !e.deniedByABAC(subject, req)
}

func hasPermission(grants []string, permission string) bool {
	return slices.Contains(grants, permission)
}

func (e *Engine) deniedByABAC(subject Subject, req Request) bool {
	for _, policy := range req.DenyPolicies {
		if matchesDenyPolicy(subject, req.Resource, policy) {
			return true
		}
	}
	return false
}

// matchesDenyPolicy evaluates a simple ABAC deny condition.
// Supported condition keys:
//   - subject.roles: required role name (string)
//   - resource.owner_id: must equal subject user id to deny
func matchesDenyPolicy(subject Subject, resource map[string]string, policy map[string]any) bool {
	if role, ok := policy["subject.roles"].(string); ok && role != "" {
		if slices.Contains(subject.Roles, role) {
			return true
		}
	}

	if expectedOwner, ok := policy["resource.owner_id"].(string); ok && expectedOwner != "" {
		if resource["owner_id"] == expectedOwner {
			return true
		}
	}

	if raw, ok := policy["resource.match"].(map[string]any); ok {
		for key, expected := range raw {
			expectedStr, ok := expected.(string)
			if !ok {
				continue
			}
			if resource[key] == expectedStr {
				return true
			}
		}
	}

	// Allow storing structured JSON string conditions.
	if rawJSON, ok := policy["expression"].(string); ok && rawJSON != "" {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(rawJSON), &parsed); err == nil {
			return matchesDenyPolicy(subject, resource, parsed)
		}
	}

	return false
}

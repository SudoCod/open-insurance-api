package authz

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
	"github.com/sudocod/open-insurance-api/services/identity/sessions"
	"go.uber.org/zap"
)

// PolicyLoader loads ABAC deny policies for a permission.
type PolicyLoader interface {
	LoadDenyPolicies(ctx context.Context, permission string) ([]map[string]any, error)
}

// Middleware authenticates Bearer tokens and enforces permissions.
type Middleware struct {
	tokens *sessions.Issuer
	engine *Engine
	policy PolicyLoader
	log    *zap.Logger
}

// NewMiddleware constructs auth middleware.
func NewMiddleware(tokens *sessions.Issuer, engine *Engine, policy PolicyLoader, log *zap.Logger) *Middleware {
	return &Middleware{tokens: tokens, engine: engine, policy: policy, log: log}
}

// Require wraps a handler with authentication and optional permission checks.
func (m *Middleware) Require(permission string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject, err := m.authenticate(r)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errorBody{Error: "unauthorized"})
			return
		}

		var denyPolicies []map[string]any
		if permission != "" && m.policy != nil {
			denyPolicies, err = m.policy.LoadDenyPolicies(r.Context(), permission)
			if err != nil {
				m.log.Error("load deny policies", zap.Error(err))
				writeJSON(w, http.StatusInternalServerError, errorBody{Error: "internal server error"})
				return
			}
		}

		if !m.engine.Allowed(subject, Request{
			Permission:   permission,
			Resource:     map[string]string{},
			DenyPolicies: denyPolicies,
		}) {
			writeJSON(w, http.StatusForbidden, errorBody{Error: "forbidden"})
			return
		}

		next.ServeHTTP(w, r.WithContext(WithSubject(r.Context(), subject)))
	})
}

func (m *Middleware) authenticate(r *http.Request) (Subject, error) {
	header := r.Header.Get("Authorization")
	if header == "" || !strings.HasPrefix(header, "Bearer ") {
		return Subject{}, sessions.ErrInvalidToken
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	claims, err := m.tokens.ParseAccessToken(token)
	if err != nil {
		return Subject{}, err
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Subject{}, sessions.ErrInvalidToken
	}

	superAdmin := claims.HasRole(permissions.RoleSuperAdmin) ||
		claims.HasPermission(permissions.WildcardPermission)

	return Subject{
		UserID:      userID,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		SuperAdmin:  superAdmin,
		Attributes: map[string]string{
			"email": claims.Email,
		},
	}, nil
}

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

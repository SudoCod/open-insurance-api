package authz

import (
	"context"

	"github.com/google/uuid"
)

type contextKey int

const subjectKey contextKey = 1

// Subject is the authenticated principal extracted from a JWT.
type Subject struct {
	UserID      uuid.UUID
	Email       string
	Roles       []string
	Permissions []string
	SuperAdmin  bool
	Attributes  map[string]string
}

// WithSubject stores the authenticated subject on the context.
func WithSubject(ctx context.Context, subject Subject) context.Context {
	return context.WithValue(ctx, subjectKey, subject)
}

// SubjectFromContext returns the authenticated subject, if present.
func SubjectFromContext(ctx context.Context) (Subject, bool) {
	subject, ok := ctx.Value(subjectKey).(Subject)
	return subject, ok
}

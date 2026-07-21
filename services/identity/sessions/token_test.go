package sessions_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/services/identity/sessions"
)

func TestIssueAndParseAccessToken(t *testing.T) {
	issuer := sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})

	userID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	token, expiresAt, err := issuer.IssueAccessToken(userID, "user@example.com", []string{"super_admin"}, []string{"*"})
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if expiresAt.Before(time.Now()) {
		t.Fatal("expected future expiry")
	}

	claims, err := issuer.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.Subject != userID.String() {
		t.Fatalf("subject = %q, want %q", claims.Subject, userID.String())
	}
	if claims.Email != "user@example.com" {
		t.Fatalf("email = %q, want user@example.com", claims.Email)
	}
	if claims.Issuer != "open-insurance-test" {
		t.Fatalf("issuer = %q, want open-insurance-test", claims.Issuer)
	}
}

func TestParseAccessTokenRejectsInvalidSignature(t *testing.T) {
	issuer := sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})
	other := sessions.NewIssuer(config.JWT{
		Secret:    "other-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})

	userID := uuid.New()
	token, _, err := issuer.IssueAccessToken(userID, "user@example.com", nil, nil)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	if _, err := other.ParseAccessToken(token); err == nil {
		t.Fatal("expected invalid token error for wrong secret")
	}
}

func TestParseAccessTokenRejectsExpiredToken(t *testing.T) {
	issuer := sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: -time.Minute,
	})

	userID := uuid.New()
	token, _, err := issuer.IssueAccessToken(userID, "user@example.com", nil, nil)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	if _, err := issuer.ParseAccessToken(token); err == nil {
		t.Fatal("expected expired token error")
	}
}

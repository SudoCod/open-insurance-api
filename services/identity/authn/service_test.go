package authn_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/services/identity/authn"
	"github.com/sudocod/open-insurance-api/services/identity/sessions"
)

type mockUserRepo struct {
	user *authn.User
	err  error
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*authn.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.user != nil && m.user.Email == email {
		return m.user, nil
	}
	return nil, nil
}

func TestLoginSuccess(t *testing.T) {
	hash, err := authn.HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	repo := &mockUserRepo{
		user: &authn.User{
			ID:           uuid.New(),
			Email:        "user@example.com",
			PasswordHash: hash,
		},
	}
	tokens := sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})
	svc := authn.NewLoginService(repo, &mockAccessLoader{}, tokens)

	result, err := svc.Login(context.Background(), "user@example.com", "secret123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.AccessToken == "" {
		t.Fatal("expected access token")
	}
	if result.TokenType != "Bearer" {
		t.Fatalf("token type = %q, want Bearer", result.TokenType)
	}
	if result.ExpiresIn <= 0 {
		t.Fatalf("expires_in = %d, want > 0", result.ExpiresIn)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	hash, err := authn.HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	repo := &mockUserRepo{
		user: &authn.User{
			ID:           uuid.New(),
			Email:        "user@example.com",
			PasswordHash: hash,
		},
	}
	svc := authn.NewLoginService(repo, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	}))

	_, err = svc.Login(context.Background(), "user@example.com", "wrong-password")
	if !errors.Is(err, authn.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginUnknownUser(t *testing.T) {
	svc := authn.NewLoginService(&mockUserRepo{}, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	}))

	_, err := svc.Login(context.Background(), "missing@example.com", "secret123")
	if !errors.Is(err, authn.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginInvalidRequest(t *testing.T) {
	svc := authn.NewLoginService(&mockUserRepo{}, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	}))

	_, err := svc.Login(context.Background(), "", "secret123")
	if !errors.Is(err, authn.ErrInvalidRequest) {
		t.Fatalf("Login() error = %v, want ErrInvalidRequest", err)
	}
}

func TestLoginRepositoryError(t *testing.T) {
	repo := &mockUserRepo{err: errors.New("db down")}
	svc := authn.NewLoginService(repo, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	}))

	_, err := svc.Login(context.Background(), "user@example.com", "secret123")
	if err == nil || errors.Is(err, authn.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want repository error", err)
	}
}

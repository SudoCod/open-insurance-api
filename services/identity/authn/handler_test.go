package authn_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/services/identity/authn"
	"github.com/sudocod/open-insurance-api/services/identity/sessions"
	"go.uber.org/zap"
)

func TestLoginHandlerSuccess(t *testing.T) {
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
	handler := authn.NewLoginHandler(svc, zap.NewNop())

	body := bytes.NewBufferString(`{"email":"user@example.com","password":"secret123"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.AccessToken == "" {
		t.Fatal("expected access_token in response")
	}
	if resp.TokenType != "Bearer" {
		t.Fatalf("token_type = %q, want Bearer", resp.TokenType)
	}
}

func TestLoginHandlerInvalidCredentials(t *testing.T) {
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
	handler := authn.NewLoginHandler(svc, zap.NewNop())

	body := bytes.NewBufferString(`{"email":"user@example.com","password":"wrong"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestLoginHandlerInvalidJSON(t *testing.T) {
	handler := authn.NewLoginHandler(authn.NewLoginService(&mockUserRepo{}, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})), zap.NewNop())

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{invalid`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestLoginHandlerMethodNotAllowed(t *testing.T) {
	handler := authn.NewLoginHandler(authn.NewLoginService(&mockUserRepo{}, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	})), zap.NewNop())

	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestLoginHandlerInternalError(t *testing.T) {
	repo := &mockUserRepo{err: errors.New("db down")}
	svc := authn.NewLoginService(repo, &mockAccessLoader{}, sessions.NewIssuer(config.JWT{
		Secret:    "test-secret",
		Issuer:    "open-insurance-test",
		AccessTTL: time.Hour,
	}))
	handler := authn.NewLoginHandler(svc, zap.NewNop())

	body := bytes.NewBufferString(`{"email":"user@example.com","password":"secret123"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", body).WithContext(context.Background())
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

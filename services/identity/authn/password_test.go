package authn_test

import (
	"strings"
	"testing"

	"github.com/sudocod/open-insurance-api/services/identity/authn"
)

func TestHashPasswordUsesArgon2id(t *testing.T) {
	hash, err := authn.HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q, want argon2id prefix", hash)
	}
}

func TestVerifyPasswordArgon2id(t *testing.T) {
	hash, err := authn.HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	ok, err := authn.VerifyPassword("secret123", hash)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if !ok {
		t.Fatal("expected password to verify")
	}

	ok, err = authn.VerifyPassword("wrong", hash)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if ok {
		t.Fatal("expected wrong password to fail verification")
	}
}

func TestVerifyPasswordRejectsNonArgon2Hash(t *testing.T) {
	ok, err := authn.VerifyPassword("secret123", "$2a$12$invalidbcrypthashvalue")
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if ok {
		t.Fatal("expected non-argon2 hash to be rejected")
	}
}

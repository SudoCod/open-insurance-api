package authn

import (
	"context"
	"fmt"
	"time"

	"github.com/sudocod/open-insurance-api/services/identity/sessions"
)

// LoginService authenticates users with email and password.
type LoginService struct {
	users  UserRepository
	access AccessLoader
	tokens *sessions.Issuer
}

// LoginResult is returned after a successful login.
type LoginResult struct {
	AccessToken string
	ExpiresIn   int64
	TokenType   string
}

// NewLoginService constructs a login service.
func NewLoginService(users UserRepository, access AccessLoader, tokens *sessions.Issuer) *LoginService {
	return &LoginService{users: users, access: access, tokens: tokens}
}

// Login verifies credentials and returns a signed JWT access token.
func (s *LoginService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	if email == "" || password == "" {
		return nil, ErrInvalidRequest
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("lookup user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	ok, err := VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}

	access, err := s.access.LoadUserAccess(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("load access: %w", err)
	}

	token, expiresAt, err := s.tokens.IssueAccessToken(user.ID, user.Email, access.Roles, access.Permissions)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return &LoginResult{
		AccessToken: token,
		ExpiresIn:   int64(time.Until(expiresAt).Seconds()),
		TokenType:   "Bearer",
	}, nil
}


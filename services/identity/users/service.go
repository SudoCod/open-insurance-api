package users

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// RoleStore assigns roles to users.
type RoleStore interface {
	SetUserRoles(ctx context.Context, userID uuid.UUID, roleNames []string) error
}

// Service implements user CRUD business logic.
type Service struct {
	users RepositoryStore
	roles RoleStore
}

// RepositoryStore is the persistence dependency for user CRUD.
type RepositoryStore interface {
	Create(ctx context.Context, email, passwordHash string) (*record, error)
	GetByID(ctx context.Context, id uuid.UUID) (*record, error)
	List(ctx context.Context, params ListParams) ([]uuid.UUID, int, error)
	Update(ctx context.Context, id uuid.UUID, email, passwordHash *string) error
	Delete(ctx context.Context, id uuid.UUID) error
	LoadRoles(ctx context.Context, userID uuid.UUID) ([]string, error)
}

// NewService constructs a user service.
func NewService(users RepositoryStore, roles RoleStore) *Service {
	return &Service{users: users, roles: roles}
}

// Create registers a new user and optional roles.
func (s *Service) Create(ctx context.Context, input CreateInput) (*Profile, error) {
	if input.Email == "" || input.Password == "" {
		return nil, ErrInvalidRequest
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	rec, err := s.users.Create(ctx, input.Email, hash)
	if err != nil {
		return nil, err
	}

	roles := input.Roles
	if len(roles) > 0 {
		if err := s.roles.SetUserRoles(ctx, rec.ID, roles); err != nil {
			return nil, fmt.Errorf("assign roles: %w", err)
		}
	} else {
		roles = []string{}
	}

	return &Profile{
		ID:        rec.ID,
		Email:     rec.Email,
		Roles:     roles,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}, nil
}

// Get returns a user profile by ID.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Profile, error) {
	rec, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	roles, err := s.users.LoadRoles(ctx, id)
	if err != nil {
		return nil, err
	}

	return &Profile{
		ID:        rec.ID,
		Email:     rec.Email,
		Roles:     roles,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}, nil
}

// List returns paginated users.
func (s *Service) List(ctx context.Context, params ListParams) (*ListResult, error) {
	if params.Limit <= 0 {
		params.Limit = 50
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}

	ids, total, err := s.users.List(ctx, params)
	if err != nil {
		return nil, err
	}

	profiles := make([]Profile, 0, len(ids))
	for _, id := range ids {
		profile, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, *profile)
	}

	return &ListResult{
		Users:  profiles,
		Total:  total,
		Limit:  params.Limit,
		Offset: params.Offset,
	}, nil
}

// Update modifies user fields.
func (s *Service) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*Profile, error) {
	if input.Email == nil && input.Password == nil && input.Roles == nil {
		return nil, ErrInvalidRequest
	}

	var passwordHash *string
	if input.Password != nil {
		if *input.Password == "" {
			return nil, ErrInvalidRequest
		}
		hash, err := hashPassword(*input.Password)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		passwordHash = &hash
	}

	if err := s.users.Update(ctx, id, input.Email, passwordHash); err != nil {
		return nil, err
	}

	if input.Roles != nil {
		if err := s.roles.SetUserRoles(ctx, id, *input.Roles); err != nil {
			return nil, fmt.Errorf("assign roles: %w", err)
		}
	}

	return s.Get(ctx, id)
}

// Delete removes a user.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.users.Delete(ctx, id)
}

// Me returns the profile for the authenticated user ID.
func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	return s.Get(ctx, userID)
}

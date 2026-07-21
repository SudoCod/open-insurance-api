package users

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

type mockRepo struct {
	records map[uuid.UUID]*record
}

func (m *mockRepo) Create(_ context.Context, email, passwordHash string) (*record, error) {
	if m.records == nil {
		m.records = map[uuid.UUID]*record{}
	}
	rec := &record{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	m.records[rec.ID] = rec
	return rec, nil
}

func (m *mockRepo) GetByID(_ context.Context, id uuid.UUID) (*record, error) {
	rec, ok := m.records[id]
	if !ok {
		return nil, ErrNotFound
	}
	return rec, nil
}

func (m *mockRepo) List(_ context.Context, _ ListParams) ([]uuid.UUID, int, error) {
	ids := make([]uuid.UUID, 0, len(m.records))
	for id := range m.records {
		ids = append(ids, id)
	}
	return ids, len(ids), nil
}

func (m *mockRepo) Update(_ context.Context, id uuid.UUID, email, passwordHash *string) error {
	rec, ok := m.records[id]
	if !ok {
		return ErrNotFound
	}
	if email != nil {
		rec.Email = *email
	}
	if passwordHash != nil {
		rec.PasswordHash = *passwordHash
	}
	rec.UpdatedAt = time.Now().UTC()
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.records[id]; !ok {
		return ErrNotFound
	}
	delete(m.records, id)
	return nil
}

func (m *mockRepo) LoadRoles(_ context.Context, id uuid.UUID) ([]string, error) {
	if _, ok := m.records[id]; !ok {
		return nil, ErrNotFound
	}
	return []string{permissions.RoleSuperAdmin}, nil
}

type mockRoles struct {
	byUser map[uuid.UUID][]string
}

func (m *mockRoles) SetUserRoles(_ context.Context, userID uuid.UUID, roleNames []string) error {
	if m.byUser == nil {
		m.byUser = map[uuid.UUID][]string{}
	}
	m.byUser[userID] = roleNames
	return nil
}

func TestServiceCreateAndGet(t *testing.T) {
	repo := &mockRepo{}
	roles := &mockRoles{}
	svc := NewService(repo, roles)

	created, err := svc.Create(context.Background(), CreateInput{
		Email:    "admin@example.com",
		Password: "secret123",
		Roles:    []string{permissions.RoleSuperAdmin},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Email != "admin@example.com" {
		t.Fatalf("email = %q", created.Email)
	}
	if len(created.Roles) != 1 || created.Roles[0] != permissions.RoleSuperAdmin {
		t.Fatalf("roles = %v", created.Roles)
	}

	got, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("id mismatch")
	}
}

func TestServiceDelete(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo, &mockRoles{})

	created, err := svc.Create(context.Background(), CreateInput{
		Email:    "delete@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := svc.Delete(context.Background(), created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := svc.Get(context.Background(), created.ID); err != ErrNotFound {
		t.Fatalf("Get() after delete error = %v, want ErrNotFound", err)
	}
}

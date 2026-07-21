package permissions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository loads roles and permissions from PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a permissions repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// LoadUserAccess returns roles and effective permissions for a user.
func (r *Repository) LoadUserAccess(ctx context.Context, userID uuid.UUID) (*Access, error) {
	roles, err := r.loadUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		if role == RoleSuperAdmin {
			return &Access{
				Roles:       roles,
				Permissions: append([]string{WildcardPermission}, All()...),
				SuperAdmin:  true,
			}, nil
		}
	}

	perms, err := r.loadUserPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &Access{
		Roles:       roles,
		Permissions: perms,
	}, nil
}

func (r *Repository) loadUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	const query = `
		SELECT ro.name
		FROM user_roles ur
		JOIN roles ro ON ro.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY ro.name
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("load user roles: %w", err)
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate roles: %w", err)
	}

	return roles, nil
}

func (r *Repository) loadUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error) {
	const query = `
		SELECT DISTINCT p.name
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY p.name
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("load user permissions: %w", err)
	}
	defer rows.Close()

	var perms []string
	for rows.Next() {
		var perm string
		if err := rows.Scan(&perm); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, perm)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate permissions: %w", err)
	}

	return perms, nil
}

// AssignRoleByName assigns a role to a user by role name.
func (r *Repository) AssignRoleByName(ctx context.Context, userID uuid.UUID, roleName string) error {
	const query = `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2
		ON CONFLICT DO NOTHING
	`

	tag, err := r.pool.Exec(ctx, query, userID, roleName)
	if err != nil {
		return fmt.Errorf("assign role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var roleExists bool
		err = r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE name = $1)`, roleName).Scan(&roleExists)
		if err != nil {
			return fmt.Errorf("check role exists: %w", err)
		}
		if !roleExists {
			return fmt.Errorf("role %q not found", roleName)
		}
	}

	return nil
}

// RoleIDByName returns a role ID by name.
func (r *Repository) RoleIDByName(ctx context.Context, roleName string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx, `SELECT id FROM roles WHERE name = $1`, roleName).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return uuid.Nil, fmt.Errorf("role %q not found", roleName)
		}
		return uuid.Nil, fmt.Errorf("lookup role: %w", err)
	}
	return id, nil
}

// SetUserRoles replaces all roles assigned to a user.
func (r *Repository) SetUserRoles(ctx context.Context, userID uuid.UUID, roleNames []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("clear user roles: %w", err)
	}

	for _, roleName := range roleNames {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = $2
		`, userID, roleName)
		if err != nil {
			return fmt.Errorf("assign role %q: %w", roleName, err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("role %q not found", roleName)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit role assignment: %w", err)
	}

	return nil
}

// LoadDenyPolicies returns ABAC deny rules for a permission (future conditions).
func (r *Repository) LoadDenyPolicies(ctx context.Context, permission string) ([]map[string]any, error) {
	const query = `
		SELECT ap.condition
		FROM access_policies ap
		JOIN permissions p ON p.id = ap.permission_id
		WHERE ap.effect = 'deny' AND p.name = $1
	`

	rows, err := r.pool.Query(ctx, query, permission)
	if err != nil {
		return nil, fmt.Errorf("load deny policies: %w", err)
	}
	defer rows.Close()

	var policies []map[string]any
	for rows.Next() {
		var condition map[string]any
		if err := rows.Scan(&condition); err != nil {
			return nil, fmt.Errorf("scan policy: %w", err)
		}
		policies = append(policies, condition)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate policies: %w", err)
	}

	return policies, nil
}

-- Roles, permissions, RBAC assignments, and ABAC policy store.

CREATE TABLE IF NOT EXISTS roles (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS permissions (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    resource    TEXT NOT NULL,
    action      TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id     UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, role_id)
);

-- ABAC policies for attribute-based allow/deny rules (evaluated after RBAC).
CREATE TABLE IF NOT EXISTS access_policies (
    id            UUID PRIMARY KEY,
    name          TEXT NOT NULL UNIQUE,
    effect        TEXT NOT NULL CHECK (effect IN ('allow', 'deny')),
    permission_id UUID REFERENCES permissions(id) ON DELETE CASCADE,
    condition     JSONB NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles (user_id);
CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id ON role_permissions (role_id);

-- Seed super_admin role and core permissions (idempotent).
INSERT INTO roles (id, name, description)
VALUES ('00000000-0000-0000-0000-000000000001', 'super_admin', 'Full platform access')
ON CONFLICT (name) DO NOTHING;

INSERT INTO permissions (id, name, resource, action, description) VALUES
    ('00000000-0000-0000-0000-000000000101', 'users:read',   'users', 'read',   'List and view users'),
    ('00000000-0000-0000-0000-000000000102', 'users:create', 'users', 'create', 'Create users'),
    ('00000000-0000-0000-0000-000000000103', 'users:update', 'users', 'update', 'Update users'),
    ('00000000-0000-0000-0000-000000000104', 'users:delete', 'users', 'delete', 'Delete users'),
    ('00000000-0000-0000-0000-000000000105', 'roles:read',   'roles', 'read',   'View roles and permissions'),
    ('00000000-0000-0000-0000-000000000106', 'roles:assign', 'roles', 'assign', 'Assign roles to users')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'super_admin'
ON CONFLICT DO NOTHING;

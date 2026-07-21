package permissions

const (
	// RoleSuperAdmin grants unrestricted access to all resources.
	RoleSuperAdmin = "super_admin"

	// WildcardPermission indicates unrestricted access (issued to super admins).
	WildcardPermission = "*"
)

const (
	UsersRead   = "users:read"
	UsersCreate = "users:create"
	UsersUpdate = "users:update"
	UsersDelete = "users:delete"
	RolesRead   = "roles:read"
	RolesAssign = "roles:assign"
)

// All returns every registered permission name.
func All() []string {
	return []string{
		UsersRead,
		UsersCreate,
		UsersUpdate,
		UsersDelete,
		RolesRead,
		RolesAssign,
	}
}

// Access holds RBAC data loaded for a user.
type Access struct {
	Roles       []string
	Permissions []string
	SuperAdmin  bool
}

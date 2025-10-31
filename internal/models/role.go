package models

// HasPermission checks if a role has specific permission
func (r *Role) HasPermission(permission string) bool {
	if r == nil || r.Permissions == nil {
		return false
	}

	for _, p := range r.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// Permission constants
type Permission string

const (
	PermissionUserRead     Permission = "users:read"
	PermissionUserWrite    Permission = "users:write"
	PermissionUserDelete   Permission = "users:delete"
	PermissionProfileRead  Permission = "profile:read"
	PermissionProfileWrite Permission = "profile:write"
)

// Convert Permission to string
func (p Permission) String() string {
	return string(p)
}

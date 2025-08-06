package commonUserSpec

type UserRole string
type UserRoleEnum map[string]UserRole

func (u UserRole) String() string {
	return string(u)
}

const (
	adminUserRole    = "admin"
	customerUserRole = "customer"
	employeeRole     = "employee"
)

var UserRoles = UserRoleEnum{
	adminUserRole:    adminUserRole,
	customerUserRole: customerUserRole,
	employeeRole:     employeeRole,
}

func (e UserRoleEnum) Customer() UserRole {
	return e[customerUserRole]
}

func (e UserRoleEnum) Employee() UserRole {
	return e[employeeRole]
}

func (e UserRoleEnum) Admin() UserRole {
	return e[adminUserRole]
}

func (e UserRoleEnum) Of(roleStr string) (UserRole, error) {
	role, ok := e[roleStr]
	if !ok {
		return "", ErrUnsupportedUserRole(roleStr)
	}

	return role, nil
}

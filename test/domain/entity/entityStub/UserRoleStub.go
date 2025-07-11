package entityStub

import (
	"example_project/domain/entity/user/spec"
)

func GetUserRole() spec.UserRole {
	return spec.UserRoles.Customer()
}

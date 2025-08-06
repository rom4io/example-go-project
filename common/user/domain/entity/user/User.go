package commonUserEntity

import (
	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	commonTime "example_project/infrastructure/tools/time"

	commonProfileEntity "example_project/common/user/domain/entity/profile"
	commonUserSpec "example_project/common/user/domain/entity/spec"
)

type User struct {
	userID    *UserID
	profile   *commonProfileEntity.Profile
	role      commonUserSpec.UserRole
	email     emailPrimitive.Email
	createdAt *commonTime.Time
}

func (u *User) UserID() *UserID {
	return u.userID
}

func (u *User) Profile() *commonProfileEntity.Profile {
	return u.profile
}

func (u *User) Role() commonUserSpec.UserRole {
	return u.role
}

func (u *User) Email() emailPrimitive.Email {
	return u.email
}

func (u *User) CreatedAt() *commonTime.Time {
	return u.createdAt
}

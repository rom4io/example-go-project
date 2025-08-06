package commonUserEntity

import (
	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	commonProfileEntity "example_project/common/user/domain/entity/profile"
	commonUserSpec "example_project/common/user/domain/entity/spec"
	"example_project/infrastructure/errors"
	commonTime "example_project/infrastructure/tools/time"
)

type UserBuilder struct {
	user   *User
	errors *errors.Errors
}

func NewBuilder() *UserBuilder {
	return &UserBuilder{
		user:   &User{},
		errors: errors.NewErrors(),
	}
}

func (b *UserBuilder) ID(id *UserID) *UserBuilder {
	b.user.userID = id
	return b
}

func (b *UserBuilder) Profile(profile *commonProfileEntity.Profile) *UserBuilder {
	b.user.profile = profile
	return b
}

func (b *UserBuilder) Role(role commonUserSpec.UserRole) *UserBuilder {
	b.user.role = role
	return b
}

func (b *UserBuilder) Email(email emailPrimitive.Email) *UserBuilder {
	b.user.email = email
	return b
}

func (b *UserBuilder) CreatedAt(createdAt *commonTime.Time) *UserBuilder {
	b.user.createdAt = createdAt
	return b
}

func (b *UserBuilder) Build() (*User, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.user, nil
}

func (b *UserBuilder) checkRequiredFields() {
	if b.user.userID == nil {
		b.errors.AddError(ErrUserIDIsRequired)
	}
	if b.user.role == "" {
		b.errors.AddError(ErrUserRoleIsRequired)
	}
	if b.user.profile == nil {
		b.errors.AddError(ErrUserProfileIsRequired)
	}
}

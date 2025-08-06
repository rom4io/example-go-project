package commonProfileEntity

import (
	"example_project/infrastructure/errors"
)

type ProfileBuilder struct {
	id         *ProfileID
	firstName  string
	lastName   string
	patronymic string

	errors *errors.Errors
}

func NewBuilder() *ProfileBuilder {
	return &ProfileBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *ProfileBuilder) ID(id *ProfileID) *ProfileBuilder {
	b.id = id
	return b
}

func (b *ProfileBuilder) FirstName(firstName string) *ProfileBuilder {
	b.firstName = firstName
	return b
}

func (b *ProfileBuilder) LastName(lastName string) *ProfileBuilder {
	b.lastName = lastName
	return b
}

func (b *ProfileBuilder) Patronymic(patronymic string) *ProfileBuilder {
	b.patronymic = patronymic
	return b
}

func (b *ProfileBuilder) Build() (*Profile, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.createFromBuilder(), nil
}

func (b *ProfileBuilder) checkRequiredFields() {
	if b.id == nil {
		b.errors.AddError(ErrProfileIDIsRequired)
	}
}

func (b *ProfileBuilder) createFromBuilder() *Profile {
	return &Profile{
		id:         b.id,
		firstName:  b.firstName,
		lastName:   b.lastName,
		patronymic: b.patronymic,
	}
}

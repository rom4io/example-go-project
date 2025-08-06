package commonProfileEntity

import (
	"fmt"
	"strings"
)

type Profile struct {
	id         *ProfileID
	firstName  string
	lastName   string
	patronymic string
}

func (p *Profile) ID() *ProfileID {
	return p.id
}

func (p *Profile) FirstName() string {
	return p.firstName
}

func (p *Profile) LastName() string {
	return p.lastName
}

func (p *Profile) Patronymic() string {
	return p.patronymic
}

func (p *Profile) FullName() string {
	fullName := fmt.Sprintf("%s %s", p.firstName, p.lastName)
	return strings.TrimSpace(fullName)
}

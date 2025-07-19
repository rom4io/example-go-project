package jwtservice

import "example_project/infrastructure/errors"

type JWTServiceBuilder struct {
	service *JWTService
	errors  *errors.Errors
}

func NewBuilder() *JWTServiceBuilder {
	return &JWTServiceBuilder{
		service: &JWTService{},
		errors:  errors.NewErrors(),
	}
}

func (b *JWTServiceBuilder) Secret(secret string) *JWTServiceBuilder {
	b.service.secret = secret
	return b
}

func (b *JWTServiceBuilder) ValidClaims(validClaims map[string]bool) *JWTServiceBuilder {
	b.service.validClaims = validClaims
	return b
}

func (b *JWTServiceBuilder) Build() (*JWTService, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.fillDefaultFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.service, nil
}

func (b *JWTServiceBuilder) checkRequiredFields() {
	if b.service.secret == "" {
		b.errors.AddError(errors.NewError("SYS", "JWTServiceBuilder: secret is required"))
	}
}

func (b *JWTServiceBuilder) fillDefaultFields() {
	if b.service.validClaims == nil {
		b.service.validClaims = map[string]bool{
			string(RoleTokenKey):       true,
			string(ScopeTokenKey):      true,
			string(expirationTokenKey): true,
		}
	}
}

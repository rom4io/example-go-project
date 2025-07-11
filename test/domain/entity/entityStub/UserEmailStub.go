package entityStub

import (
	profileEntity "example_project/domain/entity/user/email"

	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	verificationPrimitive "example_project/common/domainPrimitive/primitive/verification"
)

func GetUserEmailWithoutVerify(emailStr string) *profileEntity.UserEmail {
	email, err := emailPrimitive.EmailFrom(emailStr)
	if err != nil {
		panic(err)
	}

	userEmail, err := profileEntity.NewBuilder().
		Email(email).
		Build()

	if err != nil {
		panic(err)
	}

	return userEmail
}

func GetUserEmailWithVerify(emailStr string, verificationCodeStr string) *profileEntity.UserEmail {
	email, err := emailPrimitive.EmailFrom(emailStr)
	if err != nil {
		panic(err)
	}

	verificationCode, err := verificationPrimitive.NewVerificationCode(verificationCodeStr, 10)
	if err != nil {
		panic(err)
	}

	userEmail, err := profileEntity.NewBuilder().
		Email(email).
		VerificationCode(verificationCode).
		Build()

	if err != nil {
		panic(err)
	}

	return userEmail
}

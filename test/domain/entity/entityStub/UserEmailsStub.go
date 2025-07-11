package entityStub

import (
	"example_project/domain/entity/user/email"

	emailPrimitiveStub "example_project/common/domainPrimitive/test/testDouble/stub/email"

	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
)

func GetNonActivatedUserEmails() *emailEntity.UserEmails {
	emailStr := emailPrimitiveStub.GetEmail()
	email, err := emailPrimitive.EmailFrom(string(emailStr))
	if err != nil {
		panic(err)
	}

	userEmails, err := emailEntity.NewEmails(email)
	if err != nil {
		panic(err)
	}

	return userEmails
}

func GetActivatedUserEmails() *emailEntity.UserEmails {
	emailStr := emailPrimitiveStub.GetEmail()
	email, err := emailPrimitive.EmailFrom(string(emailStr))
	if err != nil {
		panic(err)
	}

	userEmails, err := emailEntity.NewEmails(email)
	if err != nil {
		panic(err)
	}

	activationCode, err := userEmails.GenerateActivationCode()
	if err != nil {
		panic(err)
	}

	err = userEmails.Activate(activationCode)
	if err != nil {
		panic(err)
	}

	return userEmails
}

package emailPrimitiveStub

import (
	"fmt"

	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	commonTesting "example_project/infrastructure/testing"
)

func GetEmail() emailPrimitive.Email {
	login := commonTesting.RandomDefaultStr()
	mail := commonTesting.RandomStr(7)
	emailStr := fmt.Sprintf("%s@%s.test", login, mail)

	email, err := emailPrimitive.EmailFrom(emailStr)
	if err != nil {
		panic(err)
	}

	return email
}

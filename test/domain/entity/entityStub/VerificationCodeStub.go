package entityStub

import (
	"math/rand"
	"strconv"

	verificationPrimitive "example_project/common/domainPrimitive/primitive/verification"
)

func GetVerificationCode() *verificationPrimitive.VerificationCode {
	randomCode := strconv.Itoa(1000 + rand.Intn(9000))

	verificationCode, err := verificationPrimitive.NewVerificationCode(randomCode, 10)
	if err != nil {
		panic(err)
	}

	return verificationCode
}

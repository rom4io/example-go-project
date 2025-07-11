package entityStub

import (
	agreementEntity "example_project/domain/entity/user/agreement"

	commonTime "example_project/infrastructure/tools/time"
)

func GetEmptyAgreement() *agreementEntity.Agreement {
	agreement, err := agreementEntity.NewAgreement()
	if err != nil {
		panic(err)
	}

	return agreement
}

func GetAgreement() *agreementEntity.Agreement {
	agreement, err := agreementEntity.NewBuilder().
		Accepted(true).
		AcceptedDate(commonTime.Now()).
		Build()
	if err != nil {
		panic(err)
	}

	return agreement
}

package stub

import (
	"example_project/boundary/dto"
	commonTesting "example_project/infrastructure/testing"
)

func GetRandomRegistrationUserDTO() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "123!#asfAf",
		Role:      "employee",
		Agreement: true,
	}
}

func GetRegistrationUserDTOWithoutEmail() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     "",
		Password:  "123!#asfAf",
		Role:      "employee",
		Agreement: true,
	}
}

func GetRegistrationUserDTOWithoutPassword() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "",
		Role:      "employee",
		Agreement: true,
	}
}

func GetRegistrationUserDTOWithoutRole() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "123!#asfAf",
		Role:      "",
		Agreement: true,
	}
}

func GetRegistrationUserDTOWithoutAgreement() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "123!#asfAf",
		Role:      "employee",
		Agreement: false,
	}
}

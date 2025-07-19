package stub

import (
	"example_project/boundary/dto"
	commonTesting "example_project/infrastructure/testing"
	"example_project/test/domain/entity/entityStub"
)

func GetRandomUserResponseDTO() *dto.UserResponseDTO {
	return &dto.UserResponseDTO{
		User:  entityStub.GetFullCompletedUser(),
		Token: commonTesting.RandomDefaultStr(),
	}
}

func GetRandomCrateUserDTO() *dto.CreateAdminUserDTO {
	return &dto.CreateAdminUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "123!#asfAf",
	}
}

func GetCrateUserDTOWithoutEmail() *dto.CreateAdminUserDTO {
	return &dto.CreateAdminUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     "",
		Password:  "123!#asfAf",
	}
}

func GetCrateUserDTOWithoutPassword() *dto.CreateAdminUserDTO {
	return &dto.CreateAdminUserDTO{
		FirstName: commonTesting.RandomDefaultStr(),
		LastName:  commonTesting.RandomDefaultStr(),
		Email:     commonTesting.RandomEmail(),
		Password:  "",
	}
}

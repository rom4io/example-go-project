package entityStub

import (
	profileEntity "example_project/domain/entity/user/profile"
)

func GetFullProfile() *profileEntity.Profile {
	return GetFullProfileBuilder().Build()
}

func GetFullProfileBuilder() *profileEntity.Builder {
	return profileEntity.NewBuilder().
		FirstName("FirstName").
		LastName("LastName").
		Patronymic("Patronymic")
}

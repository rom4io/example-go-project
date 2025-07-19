package dto

import userEntity "example_project/domain/entity/user"

type UserResponseDTO struct {
	User  *userEntity.User
	Token string
}

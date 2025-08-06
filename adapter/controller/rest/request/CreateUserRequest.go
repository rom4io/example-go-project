package userRestRequest

import (
	"example_project/boundary/dto"
)

type CreateUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func (r *CreateUserRequest) GetCreateUserDto() *dto.CreateUserDTO {
	return &dto.CreateUserDTO{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Password:  r.Password,
	}
}

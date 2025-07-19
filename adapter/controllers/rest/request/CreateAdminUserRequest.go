package userRestRequest

import (
	"example_project/boundary/dto"
)

type CreateAdminUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func (r *CreateAdminUserRequest) GetCreateAdminUserDto() *dto.CreateAdminUserDTO {
	return &dto.CreateAdminUserDTO{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Password:  r.Password,
	}
}

package userRestRequest

import (
	"bytes"
	"encoding/json"
	"example_project/boundary/dto"
)

type RegistrationUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Role      string `json:"role"`
	Agreement bool   `json:"agreement"`
}

func (r *RegistrationUserRequest) FillFromBytes(jsonBytes []byte) error {
	return json.NewDecoder(bytes.NewReader(jsonBytes)).Decode(r)
}

func (r *RegistrationUserRequest) GetRegistrationUserDto() *dto.RegistrationUserDTO {
	return &dto.RegistrationUserDTO{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Password:  r.Password,
		Role:      r.Role,
		Agreement: r.Agreement,
	}
}

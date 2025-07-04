package serializer

import (
	"example_project/boundary/dto"
)

func SerializeUser(user *dto.UserResponseDTO) (map[string]interface{}, error) {
	return map[string]interface{}{
		"username": user.Username,
		"email":    user.Email,
		"userId":   user.UserID,
	}, nil
}

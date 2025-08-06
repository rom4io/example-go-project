package serializer

import "example_project/boundary/dto"

const (
	ResponseUser = "user"
)

func SerializeUserResponse(userResponse *dto.UserResponseDTO) (map[string]interface{}, error) {
	result := map[string]interface{}{
		"id":        userResponse.User.ID().String(),
		"firstName": userResponse.User.Profile().FirstName(),
		"lastName":  userResponse.User.Profile().LastName(),
		"token":     userResponse.Token,
	}
	emails, exists := userResponse.User.Emails()
	if exists {
		result["activatedEmail"] = emails.ActivatedEmail().String()
		result["notActivatedEmail"] = emails.NonActivatedEmail().String()
	}
	return result, nil
}

package serializer

import (
	userEntity "example_project/domain/entity/user"
)

func SerializeUser(user *userEntity.User) (map[string]interface{}, error) {
	result := map[string]interface{}{
		"id":       user.ID().String(),
		"username": user.Profile().FullName(),
	}
	emails, exists := user.Emails()
	if exists {
		result["activatedEmail"] = emails.ActivatedEmail().String()
		result["notActivatedEmail"] = emails.NonActivatedEmail().String()
	}
	return result, nil
}

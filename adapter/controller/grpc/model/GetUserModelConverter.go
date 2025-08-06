package userGRPCModel

import (
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	userEntity "example_project/domain/entity/user"
	profileEntity "example_project/domain/entity/user/profile"
)

func ToGetUserResponse(user *userEntity.User) (*commonUserProto.GetUserResponse, error) {
	if user == nil {
		return nil, ErrUserIsRequired
	}

	profileModel := toProfileModel(user.Profile())

	userResponse := &commonUserProto.User{
		UserID:    user.ID().String(),
		Profile:   profileModel,
		Role:      user.Role().String(),
		CreatedAt: user.CreatedAt().UnixNano(),
	}

	email, emailExist := user.Email()
	if emailExist {
		userResponse.Email = email.String()
	}

	response := &commonUserProto.GetUserResponse{
		UserResponse: userResponse,
	}

	return response, nil
}

func toProfileModel(profile profileEntity.Profile) *commonUserProto.Profile {
	return &commonUserProto.Profile{
		ProfileID:  profile.ID().String(),
		FirstName:  profile.FirstName(),
		LastName:   profile.LastName(),
		Patronymic: profile.Patronymic(),
	}
}

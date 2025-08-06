package commonUserGRPCGatewayModel

import (
	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	commonProfileEntity "example_project/common/user/domain/entity/profile"
	commonUserSpec "example_project/common/user/domain/entity/spec"
	commonUserEntity "example_project/common/user/domain/entity/user"
	"example_project/infrastructure/errors"
	commonTime "example_project/infrastructure/tools/time"
)

func UserResponseToEntity(userResponse *commonUserProto.User) (*commonUserEntity.User, error) {
	if userResponse == nil {
		return nil, ErrUserResponseIsRequired
	}

	errs := errors.NewErrors()

	userID, err := commonUserEntity.UserIDFrom(userResponse.UserID)
	if err != nil {
		errs.AddError(err)
	}

	userRole, err := commonUserSpec.UserRoles.Of(userResponse.Role)
	if err != nil {
		errs.AddError(err)
	}

	profile, err := profileResponseToEntity(userResponse.Profile)
	if err != nil {
		errs.AddError(err)
	}

	userBuilder := commonUserEntity.NewBuilder().
		ID(userID).
		Role(userRole).
		Profile(profile).
		CreatedAt(commonTime.FromUnixNano(userResponse.CreatedAt))

	if userResponse.Email != "" {
		email, err := emailPrimitive.EmailFrom(userResponse.Email)
		if err != nil {
			errs.AddError(err)
		}

		userBuilder.Email(email)
	}

	if errs.IsPresent() {
		return nil, errs
	}

	return userBuilder.Build()
}

func profileResponseToEntity(response *commonUserProto.Profile) (*commonProfileEntity.Profile, error) {
	if response == nil {
		return nil, ErrProfileResponseIsRequired
	}

	errs := errors.NewErrors()

	profileID, err := commonProfileEntity.ProfileIDFrom(response.ProfileID)
	if err != nil {
		errs.AddError(err)
	}

	profileBuilder := commonProfileEntity.NewBuilder().
		ID(profileID).
		FirstName(response.FirstName).
		LastName(response.LastName)

	if errs.IsPresent() {
		return nil, errs
	}

	return profileBuilder.Build()
}

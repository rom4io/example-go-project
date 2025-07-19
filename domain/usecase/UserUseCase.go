package userUseCase

import (
	"context"
	"example_project/boundary/dto"
	repositoryInterface "example_project/boundary/repository"
	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	userEntity "example_project/domain/entity/user"
	agreementEntity "example_project/domain/entity/user/agreement"
	emailEntity "example_project/domain/entity/user/email"
	passwordEntity "example_project/domain/entity/user/password"
	profileEntity "example_project/domain/entity/user/profile"
	"example_project/domain/entity/user/spec"
	jwtservice "example_project/infrastructure/jwtService"
	jwtServiceInterface "example_project/infrastructure/jwtService/interface"
)

const globalSalt = "123"

type UserUseCase struct {
	userRepo   repositoryInterface.UserRepository
	jwtService jwtServiceInterface.JWTService
}

func (u *UserUseCase) CreateAdmin(ctx context.Context, createUserDTO *dto.CreateAdminUserDTO) (*dto.UserResponseDTO, error) {
	err := u.validateCreatAdminUserData(createUserDTO)
	if err != nil {
		return nil, err
	}
	user, err := u.createNewAdminUser(createUserDTO)
	if err != nil {
		return nil, err
	}

	err = u.userRepo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	token, err := u.jwtService.CreateUserToken(
		user.ID().String(),
		map[string]string{jwtservice.RoleTokenKey: spec.UserRoles.Admin().String()})
	if err != nil {
		return nil, err
	}

	return &dto.UserResponseDTO{User: user, Token: token}, nil
}

func (u *UserUseCase) Registration(ctx context.Context, registrationUserDTO *dto.RegistrationUserDTO) (*dto.UserResponseDTO, error) {
	err := u.validateRegistrationUserData(registrationUserDTO)
	if err != nil {
		return nil, err
	}
	user, err := u.registrationNewUser(registrationUserDTO)
	if err != nil {
		return nil, err
	}

	err = u.userRepo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	token, err := u.jwtService.CreateUserToken(
		user.ID().String(),
		map[string]string{jwtservice.RoleTokenKey: user.Role().String()})
	if err != nil {
		return nil, err
	}

	return &dto.UserResponseDTO{User: user, Token: token}, nil
}

func (u *UserUseCase) createNewAdminUser(createUserDTO *dto.CreateAdminUserDTO) (*userEntity.User, error) {
	userProfile := profileEntity.NewBuilder().
		FirstName(createUserDTO.FirstName).
		LastName(createUserDTO.LastName).
		Build()
	email, err := emailPrimitive.EmailFrom(createUserDTO.Email)
	if err != nil {
		return nil, err
	}

	emails, err := emailEntity.NewEmails(email)
	if err != nil {
		return nil, err
	}
	password, err := passwordEntity.NewPassword(createUserDTO.Password, globalSalt)
	if err != nil {
		return nil, err
	}
	agreement, err := agreementEntity.NewAgreement()
	if err != nil {
		return nil, err
	}
	user, err := userEntity.NewBuilder().
		Agreement(agreement).
		Profile(userProfile).
		Email(emails).
		Password(password).
		Role(spec.UserRoles.Admin()).
		Build()
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u *UserUseCase) registrationNewUser(registrationUserDTO *dto.RegistrationUserDTO) (*userEntity.User, error) {
	userProfile := profileEntity.NewBuilder().
		FirstName(registrationUserDTO.FirstName).
		LastName(registrationUserDTO.LastName).
		Build()
	email, err := emailPrimitive.EmailFrom(registrationUserDTO.Email)
	if err != nil {
		return nil, err
	}

	emails, err := emailEntity.NewEmails(email)
	if err != nil {
		return nil, err
	}
	password, err := passwordEntity.NewPassword(registrationUserDTO.Password, globalSalt)
	if err != nil {
		return nil, err
	}
	var agreement *agreementEntity.Agreement
	if registrationUserDTO.Agreement {
		agreement, err = agreementEntity.NewAgreement()
		if err != nil {
			return nil, err
		}
	}
	role, err := spec.UserRoles.Of(registrationUserDTO.Role)
	if err != nil {
		return nil, err
	}
	user, err := userEntity.NewBuilder().
		Agreement(agreement).
		Profile(userProfile).
		Email(emails).
		Password(password).
		Role(role).
		Build()
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u *UserUseCase) GetUserByID(ctx context.Context, userIDStr string, executorRole string) (*userEntity.User, error) {
	if !u.isAdmin(executorRole) {
		return nil, ErrPermissionDenied
	}
	if userIDStr == "" {
		return nil, ErrUserIDIsRequired
	}
	userID, err := userEntity.UserIDFrom(userIDStr)
	if err != nil {
		return nil, ErrUserIDIsInvalid
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserUseCase) GetMe(ctx context.Context, userIDStr string) (*userEntity.User, error) {
	if userIDStr == "" {
		return nil, ErrUserIDIsRequired
	}
	userID, err := userEntity.UserIDFrom(userIDStr)
	if err != nil {
		return nil, ErrUserIDIsRequired
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserUseCase) validateCreatAdminUserData(createData *dto.CreateAdminUserDTO) error {
	if createData.Email == "" {
		return ErrEmailIsRequired
	}
	if createData.Password == "" {
		return ErrPasswordIsRequired
	}
	return nil
}

func (u *UserUseCase) validateRegistrationUserData(createData *dto.RegistrationUserDTO) error {
	if createData.Email == "" {
		return ErrEmailIsRequired
	}
	if createData.Password == "" {
		return ErrPasswordIsRequired
	}
	if createData.Role == "" {
		return ErrUserRoleIsRequired
	}
	if !createData.Agreement {
		return ErrUserAgreementIsRequired
	}
	return nil
}

func (u *UserUseCase) isAdmin(executorRole string) bool {
	return executorRole == spec.UserRoles.Admin().String()
}

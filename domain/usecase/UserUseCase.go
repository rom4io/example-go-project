package userUseCase

import (
	"context"
	"example_project/boundary/dto"
	repositoryInterface "example_project/boundary/repository"
	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	userEntity "example_project/domain/entity/user"
	emailEntity "example_project/domain/entity/user/email"
	"example_project/test/domain/entity/entityStub"
)

type UserUseCase struct {
	userRepo repositoryInterface.UserRepository
}

func (u *UserUseCase) Create(ctx context.Context, createUserDTO *dto.CreateUserDTO) (*userEntity.User, error) {
	err := u.validateCreatUserData(createUserDTO)
	if err != nil {
		return nil, err
	}
	profile := entityStub.GetFullProfileBuilder().FirstName(createUserDTO.FirstName).LastName(createUserDTO.LastName).Build()
	email, err := emailPrimitive.EmailFrom(createUserDTO.Email)
	if err != nil {
		return nil, err
	}
	userEmails, err := emailEntity.NewEmails(email)
	if err != nil {
		return nil, err
	}
	user, err := entityStub.GetFullCompletedUserBuilder().Profile(profile).Email(userEmails).Build()
	if err != nil {
		return nil, err
	}

	err = u.userRepo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserUseCase) GetUserByID(ctx context.Context, userID string) (*userEntity.User, error) {
	if userID == "" {
		return nil, ErrUserIDIsRequired
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserUseCase) validateCreatUserData(createData *dto.CreateUserDTO) error {
	if createData.Email == "" {
		return ErrEmailIsRequired
	}
	if createData.Password == "" {
		return ErrPasswordIsRequired
	}
	return nil
}

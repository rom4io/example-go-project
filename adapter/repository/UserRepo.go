package userRepo

import (
	"context"
	userEntity "example_project/domain/entity/user"
	loggerInterface "example_project/infrastructure/logger/interface"
	"example_project/test/domain/entity/entityStub"
)

type UserRepo struct {
	logger loggerInterface.Logger
}

func (u *UserRepo) Save(ctx context.Context, user *userEntity.User) error {
	//TODO implement me
	u.logger.Info(ctx, "userRepo implement me")

	return nil
}

func (u *UserRepo) GetUserByID(ctx context.Context, userID *userEntity.UserID) (*userEntity.User, error) {
	//TODO implement me
	u.logger.Info(ctx, "userRepo implement me")
	return entityStub.GetFullCompletedUser(), nil
}

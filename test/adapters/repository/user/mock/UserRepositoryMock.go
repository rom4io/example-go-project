package repoMock

import (
	"context"
	userEntity "example_project/domain/entity/user"
	commonMock "example_project/infrastructure/testing/mock"
)

type UserRepositoryMock struct {
	*commonMock.BaseMock
}

func GetUserRepository() *UserRepositoryMock {
	return &UserRepositoryMock{
		commonMock.NewBaseMock(),
	}
}

func (m *UserRepositoryMock) InitRepository() error {
	_, err := m.ProcessMethod("InitRepository")
	if err != nil {
		return nil
	}

	return nil
}

func (m *UserRepositoryMock) Save(ctx context.Context, user *userEntity.User) error {
	_, err := m.ProcessMethod("Save", ctx, user)
	return err
}

func (m *UserRepositoryMock) GetUserByID(ctx context.Context, userID *userEntity.UserID) (*userEntity.User, error) {
	res, err := m.ProcessMethod("GetUserByID", ctx, userID)
	if err != nil {
		return nil, err
	}

	if res != nil {
		user, ok := res.(*userEntity.User)
		if !ok {
			panic(commonMock.ErrCannotCastResult)
		}
		return user, nil
	}

	panic("implement me")
}

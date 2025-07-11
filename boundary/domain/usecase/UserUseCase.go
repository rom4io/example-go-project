package usecaseInterface

import (
	"context"
	"example_project/boundary/dto"
	userEntity "example_project/domain/entity/user"
)

type UserUseCaseInterface interface {
	Create(ctx context.Context, createUserDTO *dto.CreateUserDTO) (*userEntity.User, error)
	GetUserByID(ctx context.Context, userID string) (*userEntity.User, error)
}

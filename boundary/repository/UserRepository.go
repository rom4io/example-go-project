package repositoryInterface

import (
	"context"
	userEntity "example_project/domain/entity/user"
)

type UserRepository interface {
	Save(ctx context.Context, user *userEntity.User) error
	GetUserByID(ctx context.Context, userID string) (*userEntity.User, error)
}

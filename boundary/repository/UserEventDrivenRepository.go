package repositoryInterface

import (
	"context"
	userEntity "example_project/domain/entity/user"
)

type UserEventDrivenRepository interface {
	GetUserByID(ctx context.Context, userID *userEntity.UserID) (*userEntity.User, error)
}

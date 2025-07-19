package usecaseInterface

import (
	"context"
	"example_project/boundary/dto"
	userEntity "example_project/domain/entity/user"
)

type UserUseCaseInterface interface {
	CreateAdmin(ctx context.Context, createData *dto.CreateAdminUserDTO) (*dto.UserResponseDTO, error)
	Registration(ctx context.Context, registrationUserDTO *dto.RegistrationUserDTO) (*dto.UserResponseDTO, error)
	GetUserByID(ctx context.Context, userIDStr string, executorRole string) (*userEntity.User, error)
	GetMe(ctx context.Context, userIDStr string) (*userEntity.User, error)
}

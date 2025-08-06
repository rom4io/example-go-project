package userGRPC

import (
	repositoryInterface "example_project/boundary/repository"
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	"example_project/infrastructure/errors"
	logInterface "example_project/infrastructure/logger/interface"
)

type UserEventDrivenControllerBuilder struct {
	userEventDrivenRepository repositoryInterface.UserEventDrivenRepository
	logger                    logInterface.Logger
	errProcessor              *errorProcessor

	errors *errors.Errors
}

func NewUserEventDrivenControllerBuilder() *UserEventDrivenControllerBuilder {
	return &UserEventDrivenControllerBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *UserEventDrivenControllerBuilder) UserEventDrivenRepository(getUserRepo repositoryInterface.UserEventDrivenRepository) *UserEventDrivenControllerBuilder {
	b.userEventDrivenRepository = getUserRepo
	return b
}

func (b *UserEventDrivenControllerBuilder) LogPublisher(logPublisher logInterface.Logger) *UserEventDrivenControllerBuilder {
	b.logger = logPublisher
	return b
}

func (b *UserEventDrivenControllerBuilder) Build() (*UserEventDrivenController, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.errProcessor = &errorProcessor{
		logger: b.logger,
	}

	return b.createFromBuilder(), nil
}

func (b *UserEventDrivenControllerBuilder) checkRequiredFields() {
	if b.userEventDrivenRepository == nil {
		b.errors.AddError(ErrUserEventDrivenRepositoryIsRequired)
	}
	if b.logger == nil {
		b.errors.AddError(ErrLogPublisherIsRequired)
	}
}

func (b *UserEventDrivenControllerBuilder) createFromBuilder() *UserEventDrivenController {
	return &UserEventDrivenController{
		UnimplementedUserEventDrivenServiceServer: commonUserProto.UnimplementedUserEventDrivenServiceServer{},
		userEventDrivenRepository:                 b.userEventDrivenRepository,
		errProcessor:                              b.errProcessor,
	}
}

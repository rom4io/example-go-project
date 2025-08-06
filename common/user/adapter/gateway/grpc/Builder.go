package commonUserGrpcGateway

import (
	"example_project/infrastructure/errors"
	"example_project/infrastructure/grpc"
	loggerInterface "example_project/infrastructure/logger/interface"
)

type UserEventDrivenGatewayBuilder struct {
	grpcBaseGateway *grpc.BaseGRPCGateway
	logPublisher    loggerInterface.Logger

	errors *errors.Errors
}

func NewBuilder() *UserEventDrivenGatewayBuilder {
	return &UserEventDrivenGatewayBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *UserEventDrivenGatewayBuilder) GRPCBaseGateway(grpcGateway *grpc.BaseGRPCGateway) *UserEventDrivenGatewayBuilder {
	b.grpcBaseGateway = grpcGateway
	return b
}

func (b *UserEventDrivenGatewayBuilder) LogPublisher(logPublisher loggerInterface.Logger) *UserEventDrivenGatewayBuilder {
	b.logPublisher = logPublisher
	return b
}

func (b *UserEventDrivenGatewayBuilder) Build() (*UserEventDrivenGateway, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.createFromBuilder(), nil
}

func (b *UserEventDrivenGatewayBuilder) checkRequiredFields() {
	if b.grpcBaseGateway == nil {
		b.errors.AddError(ErrGRPCBaseGatewayRequired)
	}
	if b.logPublisher == nil {
		b.errors.AddError(ErrLogPublisherIsRequired)
	}
}

func (b *UserEventDrivenGatewayBuilder) createFromBuilder() *UserEventDrivenGateway {
	errProcessor := &errorProcessor{
		logPublisher: b.logPublisher,
	}

	return &UserEventDrivenGateway{
		grpcBaseGateway: b.grpcBaseGateway,
		errProcessor:    errProcessor,
	}
}

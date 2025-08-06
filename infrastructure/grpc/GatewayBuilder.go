package grpc

import (
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
)

type GatewayBuilder struct {
	uri          string
	options      *GatewayOptions
	stopCh       chan struct{}
	logPublisher loggerInterface.Logger

	errors *errors.Errors
}

func NewGatewayBuilder() *GatewayBuilder {
	return &GatewayBuilder{
		errors: errors.NewErrors(),
	}
}

func (b *GatewayBuilder) URI(uri string) *GatewayBuilder {
	b.uri = uri
	return b
}

func (b *GatewayBuilder) StopCh(stopCh chan struct{}) *GatewayBuilder {
	b.stopCh = stopCh
	return b
}

func (b *GatewayBuilder) LogPublisher(logPublisher loggerInterface.Logger) *GatewayBuilder {
	b.logPublisher = logPublisher
	return b
}

func (b *GatewayBuilder) Options(options *GatewayOptions) *GatewayBuilder {
	b.options = options
	return b
}

func (b *GatewayBuilder) BuildAndStart() (*BaseGRPCGateway, error) {
	baseGateway, err := b.build()
	if err != nil {
		return nil, err
	}

	baseGateway.Start()

	return baseGateway, nil
}

func (b *GatewayBuilder) build() (*BaseGRPCGateway, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.fillDefaultFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.createFromBuilder(), nil
}

func (b *GatewayBuilder) checkRequiredFields() {
	if b.uri == "" {
		b.errors.AddError(ErrGatewayURIIsRequired)
	}
	if b.stopCh == nil {
		b.errors.AddError(ErrGatewayStopChanIsRequired)
	}
	if b.logPublisher == nil {
		b.errors.AddError(ErrGatewayLogPublisherIsRequired)
	}
}

func (b *GatewayBuilder) fillDefaultFields() {
	if b.options == nil {
		b.options = &GatewayOptions{}
	}
}

func (b *GatewayBuilder) createFromBuilder() *BaseGRPCGateway {
	return &BaseGRPCGateway{
		uri:          b.uri,
		stopCh:       b.stopCh,
		logPublisher: b.logPublisher,
		options:      b.options,
	}
}

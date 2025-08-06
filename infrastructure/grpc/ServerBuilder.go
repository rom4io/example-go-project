package grpc

import (
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
	"google.golang.org/grpc"
)

type ServerBuilder struct {
	port             string
	stopCh           chan struct{}
	logger           loggerInterface.Logger
	servicesInfoList []*serviceInfo
	servicesInfoMap  map[string]*serviceInfo
	grpcOptions      *ServerOptions

	errors *errors.Errors
}

func NewServerBuilder() *ServerBuilder {
	return &ServerBuilder{
		servicesInfoList: make([]*serviceInfo, 0),
		errors:           errors.NewErrors(),
	}
}

func (b *ServerBuilder) Port(port string) *ServerBuilder {
	b.port = port
	return b
}

func (b *ServerBuilder) AddServiceInfo(sd *grpc.ServiceDesc, ss interface{}) *ServerBuilder {
	info := &serviceInfo{
		serviceDesc:   sd,
		serviceServer: ss,
	}

	b.servicesInfoList = append(b.servicesInfoList, info)
	return b
}

func (b *ServerBuilder) StopCh(stopCh chan struct{}) *ServerBuilder {
	b.stopCh = stopCh
	return b
}

func (b *ServerBuilder) LogPublisher(logPublisher loggerInterface.Logger) *ServerBuilder {
	b.logger = logPublisher
	return b
}
func (b *ServerBuilder) ServerOptions(grpcOptions *ServerOptions) *ServerBuilder {
	b.grpcOptions = grpcOptions
	return b
}

func (b *ServerBuilder) Build() (*GRPCServer, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.fillServicesInfoMap()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.createFromBuilder(), nil
}

func (b *ServerBuilder) checkRequiredFields() {
	if b.port == "" {
		b.errors.AddError(ErrServerPortIsRequired)
	}
	if b.stopCh == nil {
		b.errors.AddError(ErrServerStopChIsRequired)
	}
	if b.logger == nil {
		b.errors.AddError(ErrServerLogPublisherIsRequired)
	}
	if len(b.servicesInfoList) == 0 {
		b.errors.AddError(ErrServerServicesNotFound)
	}
}

func (b *ServerBuilder) fillServicesInfoMap() {
	servicesMap := make(map[string]*serviceInfo, 0)

	for _, serviceInfo := range b.servicesInfoList {
		if serviceInfo.serviceDesc == nil {
			b.errors.AddError(ErrServiceDescIsNil)
			return
		}
		if serviceInfo.serviceServer == nil {
			b.errors.AddError(ErrServiceServerIsNil)
			return
		}

		servicesMap[serviceInfo.serviceDesc.ServiceName] = serviceInfo
	}

	b.servicesInfoMap = servicesMap
}

func (b *ServerBuilder) createFromBuilder() *GRPCServer {
	return &GRPCServer{
		port:         b.port,
		stopCh:       b.stopCh,
		logPublisher: b.logger,
		servicesInfo: b.servicesInfoMap,
		grpcOptions:  b.grpcOptions,
	}
}
